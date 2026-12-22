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
)

// stuckToy is toy whose first Shape blocks until release closes: work in
// todd's own process that does not look at the deadline (#1775). Only the
// edit check asks for a Shape, so Check's own steps around it never block.
type stuckToy struct {
	toy.Toy
	started *atomic.Bool
	release chan struct{}
}

func (s stuckToy) Shape(src []byte) (lang.Shape, error) {
	if s.started.CompareAndSwap(false, true) {
		<-s.release
	}
	return s.Toy.Shape(src)
}

// In-process work past the deadline ends the check with the deadline deny
// when the backstop timer fires: at the deadline plus the stop grace of a
// tool run (Q141). The fake timer fires at once, so the test waits for no
// grace; red, it fails at its own limit.
func TestCheckEndsAtTheBackstop(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyTreeAdd("$1 + $2")})
	l := stuckToy{started: new(atomic.Bool), release: make(chan struct{})}
	c := runner.ConfigFrom([]string{"TODD_DEADLINE=1h"})
	c.KillGrace = 100 * time.Millisecond // the run's stop: kill 0.1 s, pipe 1.1 s (#996)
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
	done := make(chan judge.Verdict, 1)
	t.Cleanup(func() { close(l.release); <-done }) // no goroutine stays

	go func() { done <- Check(git.Adapter{}, l, c, root, "calc.toy", toyTreeAdd("$1 * $2")) }()

	var got judge.Verdict
	select {
	case got = <-done:
		done <- got // for the cleanup
	case <-time.After(2 * time.Second):
		t.Fatal("the check did not end at the backstop")
	}
	want := "the check took longer than TODD_DEADLINE (1h0m0s): try the edit again, finished runs are kept; if it ends here again, tell the maintainer"
	if got.Verdict != "deny" || got.Cause != "todd-error" || got.Reason != want {
		t.Errorf("got %+v, want deny todd-error %q", got, want)
	}
	select {
	case d := <-asked:
		if want := time.Hour + 2200*time.Millisecond; d > want || d < want-50*time.Millisecond {
			t.Errorf("backstop at %v, want the deadline plus the run's kill and pipe grace plus 1s (%v)", d, want)
		}
	default:
		t.Error("no backstop timer")
	}
}
