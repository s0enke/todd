package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs"
)

// stuckHookLang is a language whose first Shape blocks until release
// closes: work in todd's own process that does not look at the deadline
// (#1775). Every Shape is the same, so the released edit check ends as
// code-unchanged; its second Shape closes ended.
type stuckHookLang struct {
	lang.Language
	calls   *atomic.Int32
	release chan struct{}
	ended   chan struct{}
}

func (s stuckHookLang) Shape([]byte) (lang.Shape, error) {
	switch s.calls.Add(1) {
	case 1:
		<-s.release
	case 2:
		defer close(s.ended)
	}
	return lang.Shape{}, nil
}

// The hook answers a check that its backstop ended (#1775) with the
// deadline deny, and writes the check's verdict line to the metrics file.
// The check gets a stuck language and a timer that fires at once.
func TestHookPreDeniesAtTheBackstop(t *testing.T) {
	t.Setenv("TODD_DEADLINE", "1h")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	metrics := filepath.Join(t.TempDir(), "metrics")
	t.Setenv("TODD_METRICS", metrics)
	dir := fixture.Committed(t, map[string]string{
		"toy.mod":       "",
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	calls, release, ended := new(atomic.Int32), make(chan struct{}), make(chan struct{})
	t.Cleanup(func() { // the released edit check has ended; a hook that never started it does not hang the test
		close(release)
		select {
		case <-ended:
		case <-time.After(5 * time.Second):
		}
	})
	stuck := func(v vcs.VCS, l lang.Language, c runner.Config, root, file, content string) (judge.Verdict, []domainevent.Event) {
		c.After = func(time.Duration) <-chan time.Time {
			fire := make(chan time.Time, 1)
			fire <- time.Now()
			return fire
		}
		return check.CheckEvents(runwire.Broker, runwire.Kept, v, stuckHookLang{Language: l, calls: calls, release: release, ended: ended}, c, root, file, content)
	}
	payload, _ := json.Marshal(map[string]any{"tool_name": "Edit", "tool_input": toolInput{
		FilePath: filepath.Join(dir, "calc.toy"), OldString: "$1 + $2", NewString: "$2 + $1",
	}})
	stdin, stdout := filepath.Join(t.TempDir(), "in"), filepath.Join(t.TempDir(), "out")
	if err := os.WriteFile(stdin, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	in, _ := os.Open(stdin)
	out, _ := os.Create(stdout)
	was, wasOut := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = in, out
	defer func() { os.Stdin, os.Stdout = was, wasOut }()

	done := make(chan struct{})
	go func() { hookPre(stuck, git.Adapter{}); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the hook did not answer within 2 s")
	}

	b, _ := os.ReadFile(stdout)
	var got hookDecision
	_ = json.Unmarshal(b, &got)
	want := "todd-error: the check took longer than TODD_DEADLINE (1h0m0s): try the edit again, finished runs are kept; if it ends here again, tell the maintainer"
	if d := got.HookSpecificOutput; d.PermissionDecision != "deny" || d.PermissionDecisionReason != want {
		t.Errorf("stdout %q; want deny %q", b, want)
	}
	m, _ := os.ReadFile(metrics)
	if line := `"msg":"check","file":"calc.toy","verdict":"deny","cause":"todd-error"`; !strings.Contains(string(m), line) {
		t.Errorf("metrics have no %s: %q", line, m)
	}
}
