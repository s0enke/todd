package check

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// slowResultsToy is toy with a toolchain fingerprint, so the check has an
// outcome store (#967), that blocks, until release closes, in its second
// ParseUnits: work in todd's own process after finished runs. A test
// edit's check runs the tests, which stores their results (Q88), maps the
// tree in full, then maps the new test: the second ParseUnits. It closes
// stuck when it blocks; released, it fails, so the check it stalled ends
// with no map, store or mutation run left to write.
type slowResultsToy struct {
	toy.Toy
	maps    *atomic.Int32
	stuck   chan struct{}
	release chan struct{}
}

func (slowResultsToy) Fingerprint() []string { return []string{"bash", "-c", "echo toy"} }

func (s slowResultsToy) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	if s.maps.Add(1) == 2 {
		close(s.stuck)
		<-s.release
		return lang.CoverageMap{}, errors.New("released")
	}
	return s.Toy.ParseUnits(stdout)
}

// The retry of a check that its backstop ended gets the head start of
// #1096: the runs that finished before the stall were stored, so the retry
// takes their results from the store (#1775). The edit adds a test; the
// backstop fires once the check is stuck, every other limit is real.
func TestBackstopRetryHitsTheStore(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	shadows := t.TempDir()
	t.Setenv("TMPDIR", shadows) // the checks' shadow copies: all gone once the stalled check has ended
	test := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": toyTreeAdd("$1 + $2"), "calc_test.toy": test})
	edit := test + "test_add_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n"
	l := slowResultsToy{maps: new(atomic.Int32), stuck: make(chan struct{}), release: make(chan struct{})}
	t.Cleanup(func() { // the stalled check ends before the env and the temp dirs go
		close(l.release)
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			if e, _ := os.ReadDir(shadows); len(e) == 0 {
				return
			}
		}
	})
	first := runner.ConfigFrom([]string{"TODD_DEADLINE=1h", "TODD_METRICS=" + filepath.Join(t.TempDir(), "first")})
	first.After = func(d time.Duration) <-chan time.Time {
		if d <= time.Hour { // a run's limit or grace
			return time.After(d)
		}
		fire := make(chan time.Time, 1) // the backstop: once the check is stuck
		go func() { <-l.stuck; fire <- time.Now() }()
		return fire
	}
	ended := make(chan judge.Verdict, 1)
	go func() {
		ended <- Check(runwire.Broker, runwire.Kept, git.Adapter{}, l, first, root, "calc_test.toy", edit)
	}()
	select {
	case v := <-ended:
		if v.Cause != "todd-error" || !strings.HasPrefix(v.Reason, "the check took longer than TODD_DEADLINE") {
			t.Fatalf("first check: %s %q, want the deadline deny at the backstop", v.Cause, v.Reason)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the first check did not end within 30 s")
	}

	retry := filepath.Join(t.TempDir(), "retry")
	Check(runwire.Broker, runwire.Kept, git.Adapter{}, l, runner.ConfigFrom([]string{"TODD_DEADLINE=1h", "TODD_METRICS=" + retry}), root, "calc_test.toy", edit) // l blocks only once

	b, _ := os.ReadFile(retry)
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var m map[string]any
		if d.Decode(&m) != nil {
			break
		}
		if m["msg"] == "store hit" && m["store"] == "named tests" {
			return
		}
	}
	f, _ := os.ReadFile(first.Metrics)
	t.Errorf("the retry took no test result from the store: %s\nthe first check: %s", b, f)
}
