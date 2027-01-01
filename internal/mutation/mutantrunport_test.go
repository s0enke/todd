package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// The run of a mutant that is not stored logs a miss that names the mutant
// (#1595); the next check takes that run and logs a hit.
func TestMutantRunLogsItsMiss(t *testing.T) {
	root, l, c := caughtInRoot(t), wholeKeyed{}, caughtStoreConfig(t)
	for _, tc := range []struct{ check, msg string }{{"the first check", "store miss"}, {"the second check", "store hit"}} {
		c.Outcomes, c.Metrics = &runner.OutcomeCache{Lang: l, Root: root}, filepath.Join(t.TempDir(), "metrics.jsonl")

		MutantResult(git.Adapter{}, make([]string, 1), 0, l, c, root, map[string]string{"calc.toy": wholeKeyMutated}, wholeKeyUnits, caughtInMutant("calc.toy:2"))

		n := 0
		for _, rec := range metricsNamed(t, c.Metrics, tc.msg) {
			if rec["store"] == "mutant" && rec["file"] == "calc.toy" && rec["mutant"] == "calc.toy:2" {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%s: %d lines %q of the mutant, want 1", tc.check, n, tc.msg)
		}
	}
}

// The run of a mutant on all tests is alone from its start (#865): it waits
// for the runs in flight, and none starts beside it.
func TestMutantRunOfAllTestsIsAlone(t *testing.T) {
	root, c := caughtInRoot(t), runner.LoadConfig()
	c.TestTimeout = 10 * time.Second
	runner.Alone.RLock() // the run of another mutant
	done := make(chan struct{})
	go func() {
		defer close(done)
		MutantResult(git.Adapter{}, make([]string, 1), 0, wholeKeyed{}, c, root, nil, func(lang.Mutant) []lang.Unit { return nil }, caughtInMutant("calc.toy:2"))
	}()

	for waits := false; !waits; time.Sleep(time.Millisecond) {
		select {
		case <-done:
			t.Error("the run of all tests ran beside the run of another mutant")
			waits = true
		default:
			if waits = !runner.Alone.TryRLock(); !waits {
				runner.Alone.RUnlock()
			}
		}
	}
	runner.Alone.RUnlock()
	<-done
}
