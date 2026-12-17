package mutation

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"golang.org/x/sync/semaphore"

	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A synctest bubble sees a package that takes the slots while it holds one
// as blocked for good (#1427): a slot test below that deadlocks so hangs at
// synctest.Wait and fails, and never passes by luck.
func TestSynctestSeesAnAcquireWhileHolding(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := semaphore.NewWeighted(passOnePackages)
		ctx, cancel := context.WithCancel(context.Background())
		_ = s.Acquire(ctx, 1) // another package's slot
		done := make(chan error)
		go func() {
			_ = s.Acquire(ctx, 1)
			done <- s.Acquire(ctx, passOnePackages) // never: it holds one itself
		}()

		synctest.Wait()

		select {
		case err := <-done:
			t.Fatalf("an acquire of every slot while holding one returned (%v)", err)
		default:
		}
		cancel()
		if err := <-done; err == nil {
			t.Error("the blocked acquire took the slots after its cancel")
		}
	})
}

// alone runs its rerun with no other package of pass one running (Q77,
// #1427): package 0 gives up its slot, waits for 1 and 2 to end, and
// runs by itself. Every slot is free again once pass one ends.
func TestAloneRunsWithNoOtherPackage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, slots := slotsOf(parallelResolver{}, runner.Config{})
		var mu sync.Mutex
		now, during := 0, -1
		packagesIn(slots, 3, func(i int) {
			mu.Lock()
			now++
			mu.Unlock()
			time.Sleep(time.Second)
			if i == 0 {
				alone(c, func() {
					mu.Lock()
					during = now
					mu.Unlock()
				})
			}
			time.Sleep(time.Second)
			mu.Lock()
			now--
			mu.Unlock()
		})

		if during != 1 {
			t.Errorf("%d packages ran during the rerun alone, want 1, its own", during)
		}
		if slots == nil || !slots.TryAcquire(passOnePackages) {
			t.Error("a slot is still held after pass one ended")
		}
	})
}

// A pass one inside another's package runs in that package's slot and
// takes none of its own (#1427): the slots' queue would deadlock it. An
// adapter whose timeouts count as kills has no slots (Q106).
func TestSlotsOfANestedPassOneTakesNone(t *testing.T) {
	outer, slots := slotsOf(parallelResolver{}, runner.Config{})
	if slots == nil || outer.Slots != slots {
		t.Fatalf("outer slots %v, config's %v; want the same new slots", slots, outer.Slots)
	}
	inner, none := slotsOf(parallelResolver{}, outer)
	if none != nil || inner.Slots != slots {
		t.Errorf("nested slots %v, config's %v; want none to take, the outer ones carried", none, inner.Slots)
	}
	if plain, s := slotsOf(toy.Toy{}, runner.Config{}); s != nil || plain.Slots != nil {
		t.Errorf("toy's slots %v; want none, one package at a time", s)
	}
}

// Without slots, pass one runs its packages one at a time (Q106).
func TestPackagesInWithoutSlotsRunsOneAtATime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		now, most := 0, 0
		packagesIn(nil, 3, func(int) {
			mu.Lock()
			now++
			most = max(most, now)
			mu.Unlock()
			time.Sleep(time.Second)
			mu.Lock()
			now--
			mu.Unlock()
		})

		if most != 1 {
			t.Errorf("%d packages ran at once without slots, want 1", most)
		}
	})
}
