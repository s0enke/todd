package mutation

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
)

// An unconfirmed mutant's rerun alone waits for the other package in pass
// one's slots to end, and its package keeps its own slot afterwards
// (#1427, Q77).
func TestResolvedWaitsForTheOtherPackages(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	runs := filepath.Join(t.TempDir(), "runs")
	l := resolving{reruns: map[string]string{"u1": "echo 'e u1' > report"}, runs: runs}
	c, slots := slotsOf(l, runner.Config{MutationTimeout: time.Minute})
	if !slots.TryAcquire(2) { // its own package's, and another's
		t.Fatal("new slots are taken")
	}
	done := make(chan string)
	go func() {
		_, problem := resolvedWith(git.Adapter{}, l, resolveRun{}, c, root, ".", nil, nil, []byte("k k1\nu u1\n"), unmutated{}, nil)
		done <- problem
	}()

	time.Sleep(200 * time.Millisecond)
	if _, err := os.Stat(runs); err == nil {
		t.Error("u1 reran while another package held its slot")
	}
	slots.Release(1) // the other package ends
	if problem := <-done; problem != "" {
		t.Fatal(problem)
	}
	if !slots.TryAcquire(1) || slots.TryAcquire(1) {
		t.Error("want one slot free, the package's own still held")
	}
}
