package mutation

import (
	"testing"
	"testing/synctest"

	"golang.org/x/sync/semaphore"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/runner"
)

// passOneMappedIn runs each package in one of its slots (#1427): while a
// rerun alone holds them all, no package starts.
func TestPassOneMappedInWaitsForASlot(t *testing.T) {
	root := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		slots := semaphore.NewWeighted(passOnePackages)
		if !slots.TryAcquire(passOnePackages) {
			t.Fatal("new slots are taken")
		}
		ran := make(chan bool, 1)
		r := mappedRuns{
			none:  func(string, []string) bool { return false },
			reach: func(string) map[string]bool { return nil },
			mapped: func(*outcomes.Check, string, []string, string, map[string]string) ([]lang.Mutant, string) {
				return nil, ""
			},
			plain: func(pkg string, _ cycle.Target) ([]lang.Mutant, string) {
				ran <- true
				return []lang.Mutant{{File: pkg}}, ""
			},
		}
		done := make(chan []lang.Mutant)
		go func() {
			left, _ := passOneMappedIn(base.Kept, git.Adapter{}, map[string]cycle.Target{"a": {Whole: true}}, toy.Toy{}, slots, runner.Config{}, root, nil, r)
			done <- left
		}()

		synctest.Wait()
		if len(ran) != 0 {
			t.Error("a package ran while every slot was held")
		}
		slots.Release(passOnePackages)
		if left := <-done; len(left) != 1 || left[0].File != "a" {
			t.Errorf("left %v, want a's mutant", left)
		}
	})
}
