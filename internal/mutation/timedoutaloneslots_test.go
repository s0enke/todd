package mutation

import (
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// lockedRuns is deferringPassOne whose runs a test may read while the
// helper runs.
type lockedRuns struct {
	deferringPassOne
	mu *sync.Mutex
}

func (l lockedRuns) PassOneFor(run lang.PassOneRun) lang.Language {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.deferringPassOne.PassOneFor(run)
}

func (l lockedRuns) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(*l.runs)
}

// The rerun alone of a package's timed-out mutants waits for the other
// package in pass one's slots to end, and its package keeps its own slot
// afterwards (#1427).
func TestTimedOutAloneWaitsForTheOtherPackages(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var runs []lang.PassOneRun
	l := lockedRuns{deferringPassOne{runs: &runs}, &sync.Mutex{}}
	c, slots := slotsOf(l, runner.Config{MutationTimeout: time.Minute})
	if !slots.TryAcquire(2) { // its own package's, and another's
		t.Fatal("new slots are taken")
	}
	done := make(chan string)
	go func() {
		_, problem := timedOutAlone(toddignore.VCS, l, l, c, root, ".", nil, nil, lang.PassOneRun{}, []lang.Mutant{{ID: "t1"}})
		done <- problem
	}()

	time.Sleep(200 * time.Millisecond)
	if n := l.count(); n != 0 {
		t.Errorf("%d helper runs while another package held its slot, want none", n)
	}
	slots.Release(1) // the other package ends
	if problem := <-done; problem != "" {
		t.Fatal(problem)
	}
	if !slots.TryAcquire(1) || slots.TryAcquire(1) {
		t.Error("want one slot free, the package's own still held")
	}
}
