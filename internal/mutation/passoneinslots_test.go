package mutation

import (
	"testing"
	"testing/synctest"

	"golang.org/x/sync/semaphore"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
)

// passOneIn runs each package in one of its slots (#1427): while a rerun
// alone holds them all, no package starts.
func TestPassOneInWaitsForASlot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		slots := semaphore.NewWeighted(passOnePackages)
		if !slots.TryAcquire(passOnePackages) {
			t.Fatal("new slots are taken")
		}
		targets := map[string]cycle.Target{"a": {Whole: true}}
		ran := make(chan bool, 1)
		done := make(chan []lang.Mutant)
		go func() {
			left, _ := passOneIn(targets, slots, func(lang.Mutant) bool { return true }, func(pkg string, _ []string) (map[lang.Mutant]bool, string) {
				ran <- true
				return map[lang.Mutant]bool{{File: pkg}: true}, ""
			})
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
