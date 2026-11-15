package covcache

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
)

// The tree leaves out what .toddignore lists, tracked or not (Q78): a
// change there reruns nothing in the coverage map.
func TestScanLeavesOutToddignored(t *testing.T) {
	root := fixture.Committed(t, map[string]string{".toddignore": "notes/\n", "notes/old.md": "tracked\n", "calc.go": "package calc\n"})
	fixture.WriteFile(t, filepath.Join(root, "notes/new.md"), "untracked\n")

	tree, err := Scan(root, golang.Go{})

	_, old := tree.Files["notes/old.md"]
	_, fresh := tree.Files["notes/new.md"]
	if _, calc := tree.Files["calc.go"]; err != nil || old || fresh || !calc {
		t.Errorf("got notes/old.md %v, notes/new.md %v, calc.go %v (err %v); want only calc.go", old, fresh, calc, err)
	}
}
