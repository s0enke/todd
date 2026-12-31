package covcache

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/staleness"
)

// The tree leaves out what .toddignore lists, tracked or not (Q78): a
// change there reruns nothing in the coverage map.
func TestScanLeavesOutToddignored(t *testing.T) {
	root := fixture.Committed(t, map[string]string{".toddignore": "notes/\n", "notes/old.md": "tracked\n", "calc.toy": "x=1\n"})
	fixture.WriteFile(t, filepath.Join(root, "notes/new.md"), "untracked\n")

	tree, err := staleness.Scan(git.Adapter{}, root, toy.Toy{})

	_, old := tree.Files["notes/old.md"]
	_, fresh := tree.Files["notes/new.md"]
	if _, calc := tree.Files["calc.toy"]; err != nil || old || fresh || !calc {
		t.Errorf("got notes/old.md %v, notes/new.md %v, calc.toy %v (err %v); want only calc.toy", old, fresh, calc, err)
	}
}
