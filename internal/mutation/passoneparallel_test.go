package mutation

import (
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/runner"
)

// parallelResolver is toy as a lang.Resolver: a load timeout there costs a
// rerun alone, never a kill, so its packages may run at once (#1427). Its
// Resolver methods never run here.
type parallelResolver struct {
	toy.Toy
	lang.Resolver
}

// inFlight counts the package runs at once and keeps the most it saw.
type inFlight struct {
	mu       sync.Mutex
	now, max int
}

// run holds a package's run until two run at once, or a second passed.
func (f *inFlight) run() {
	f.mu.Lock()
	f.now++
	f.max = max(f.max, f.now)
	f.mu.Unlock()
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		f.mu.Lock()
		both := f.now >= 2
		f.mu.Unlock()
		if both {
			break
		}
	}
	time.Sleep(20 * time.Millisecond) // a third run, if one may start, starts now
	f.mu.Lock()
	f.now--
	f.mu.Unlock()
}

// Pass one runs its packages at once, at most passOnePackages at a time
// (#1427), for an adapter whose load timeouts rerun alone.
func TestPassOneMappedRunsTwoPackagesAtOnce(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(12)) // the cap holds on any number of cores
	f := &inFlight{}
	targets := map[string]cycle.Target{"a": {Whole: true}, "b": {Whole: true}, "c": {Whole: true}}
	r := mappedRuns{
		none:  func(string, []string) bool { return false },
		reach: func(string) map[string]bool { return nil },
		mapped: func(*outcomes.Check, string, []string, string, map[string]string) ([]lang.Mutant, string) {
			return nil, ""
		},
		plain: func(pkg string, _ cycle.Target) ([]lang.Mutant, string) {
			f.run()
			return []lang.Mutant{{File: pkg}}, ""
		},
	}

	_, slots := slotsOf(parallelResolver{}, runner.Config{})
	left, problem := passOneMappedIn(base.Kept, git.Adapter{}, targets, parallelResolver{}, slots, runner.Config{}, t.TempDir(), nil, r)

	if problem != "" {
		t.Fatal(problem)
	}
	if f.max != 2 {
		t.Errorf("%d package runs at once, want 2 (passOnePackages)", f.max)
	}
	if len(left) != 3 || left[0].File != "a" || left[1].File != "b" || left[2].File != "c" {
		t.Errorf("left %v, want a, b and c's mutants in package order", left)
	}
}
