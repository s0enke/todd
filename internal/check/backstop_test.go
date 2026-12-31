package check

import (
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

// stuckToy is toy whose first Shape blocks until release closes: work in
// todd's own process that does not look at the deadline (#1775). Only the
// edit check asks for a Shape, so Check's own steps around it never block.
// Every Shape is the same, so the released edit check ends at once as
// code-unchanged, with no tool run; its second Shape closes ended.
type stuckToy struct {
	toy.Toy
	calls   *atomic.Int32
	release chan struct{}
	ended   chan struct{}
}

func (s stuckToy) Shape([]byte) (lang.Shape, error) {
	switch s.calls.Add(1) {
	case 1:
		<-s.release
	case 2:
		defer close(s.ended)
	}
	return lang.Shape{}, nil
}

// In-process work past the deadline ends the check with the deadline deny
// when the backstop timer fires: at the deadline plus the stop grace of a
// tool run (Q141). The fake timer fires at once, so the test waits for no
// grace; red, it fails at its own limit.
func TestCheckEndsAtTheBackstop(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	root := fixture.Committed(t, map[string]string{"calc.toy": toyTreeAdd("$1 + $2")})
	l := stuckToy{calls: new(atomic.Int32), release: make(chan struct{}), ended: make(chan struct{})}
	c := runner.ConfigFrom([]string{"TODD_DEADLINE=1h"})
	c.KillGrace = 2 * time.Second // the run's stop: kill 2 s, pipe 3 s (#996); no tool run starts, so no wait
	asked := make(chan time.Duration, 1)
	c.After = func(d time.Duration) <-chan time.Time { // every limit fires at once
		select {
		case asked <- d:
		default:
		}
		fire := make(chan time.Time, 1)
		fire <- time.Now()
		return fire
	}
	t.Cleanup(func() { close(l.release); <-l.ended }) // the released edit check has ended

	done := make(chan judge.Verdict, 1)
	go func() {
		done <- Check(runwire.Broker, runwire.Kept, git.Adapter{}, l, c, root, "calc.toy", toyTreeAdd("$1 * $2"))
	}()

	var got judge.Verdict
	select {
	case got = <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the check did not end at the backstop")
	}
	want := "the check took longer than TODD_DEADLINE (1h0m0s): try the edit again, finished runs are kept; if it ends here again, tell the maintainer"
	if got.Verdict != "deny" || got.Cause != "todd-error" || got.Reason != want {
		t.Errorf("got %+v, want deny todd-error %q", got, want)
	}
	select {
	case d := <-asked:
		if want := time.Hour + 6*time.Second; d > want || d < want-time.Second {
			t.Errorf("backstop at %v, want the deadline plus the run's kill and pipe grace plus 1s (%v)", d, want)
		}
	default:
		t.Error("no backstop timer")
	}
}
