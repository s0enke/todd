package check

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// slowResultsToy is toy with a toolchain fingerprint, so the check has an
// outcome store (#967), that blocks, until release closes, in its second
// ParseUnits: work in todd's own process after finished runs. A test
// edit's check runs the tests, which stores their results (Q88), maps the
// tree in full, then maps the new test: the second ParseUnits. It closes
// stuck when it blocks and returned when it goes on.
type slowResultsToy struct {
	toy.Toy
	maps     *atomic.Int32
	stuck    chan struct{}
	release  chan struct{}
	returned chan struct{}
}

func (slowResultsToy) Fingerprint() []string { return []string{"bash", "-c", "echo toy"} }

func (s slowResultsToy) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	if s.maps.Add(1) == 2 {
		close(s.stuck)
		<-s.release
		close(s.returned)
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
	test := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": toyTreeAdd("$1 + $2"), "calc_test.toy": test})
	edit := test + "test_add_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n"
	l := slowResultsToy{maps: new(atomic.Int32), stuck: make(chan struct{}), release: make(chan struct{}), returned: make(chan struct{})}
	t.Cleanup(func() { // the stalled check goes on before the temp dirs go
		close(l.release)
		select {
		case <-l.returned:
		case <-time.After(5 * time.Second):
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
	ended := make(chan string, 1)
	go func() { ended <- Check(git.Adapter{}, l, first, root, "calc_test.toy", edit).Cause }()
	select {
	case cause := <-ended:
		if cause != "todd-error" {
			t.Fatalf("first check: cause %q, want todd-error at the backstop", cause)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the first check did not end within 30 s")
	}

	retry := filepath.Join(t.TempDir(), "retry")
	Check(git.Adapter{}, l, runner.ConfigFrom([]string{"TODD_DEADLINE=1h", "TODD_METRICS=" + retry}), root, "calc_test.toy", edit) // l blocks only once

	b, _ := os.ReadFile(retry)
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var m map[string]any
		if d.Decode(&m) != nil {
			break
		}
		if m["msg"] == "store hit" {
			return
		}
	}
	f, _ := os.ReadFile(first.Metrics)
	t.Errorf("the retry logged no store hit: %s\nthe first check: %s", b, f)
}
