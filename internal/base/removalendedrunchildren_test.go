package base

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The map a removal's end writes still says what child processes ran
// (#1740): without it, the next check would build the map again.
func TestRemovalEndedRunKeepsChildren(t *testing.T) {
	root, last, moved := feeStarted(t)
	if !last.Tree.Children {
		t.Fatal("the last green's map does not say what child processes ran")
	}

	RemovalEndedRun(runwire.Kept, feeRepo(t, root), toy.Toy{}, runner.LoadConfig(), root, "fee_test.toy", feeEnd, judge.Allowed("refactor", judge.State{Result: lang.Green}), moved, map[string]string{"fee.toy": feeRemoved})

	if saved, _ := feeEnded(t, root); !saved.Tree.Children {
		t.Error("the map after the removal's end does not say what child processes ran")
	}
}
