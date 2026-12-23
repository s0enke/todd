package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
)

// A report with no unconfirmed mutant reruns nothing, so its package does
// not wait for the other package's slot (#1427): pass one stays a rolling
// window of passOnePackages, not pairs in lockstep.
func TestResolvedWithNothingToRerunKeepsItsSlot(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	l := resolving{runs: filepath.Join(t.TempDir(), "runs")}
	c, slots := slotsOf(l, runner.Config{MutationTimeout: time.Minute})
	if !slots.TryAcquire(2) { // its own package's, and another's
		t.Fatal("new slots are taken")
	}
	done := make(chan string, 1)
	go func() {
		_, problem := resolvedWith(git.Adapter{}, l, resolveRun{}, c, root, ".", nil, nil, []byte("k k1\ne e1\n"), unmutated{}, nil)
		done <- problem
	}()

	select {
	case problem := <-done:
		if problem != "" {
			t.Fatal(problem)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("resolved waited for the other package's slot with nothing to rerun")
	}
	slots.Release(1) // the other package ends
	if !slots.TryAcquire(1) || slots.TryAcquire(1) {
		t.Error("want one slot free, the package's own still held")
	}
}
