package outcomes_test

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/outcomes"
)

// The key leaves out what .toddignore lists, tracked or not (Q78): a
// change there reuses every stored outcome.
func TestScanLeavesOutToddignored(t *testing.T) {
	root := fixture.Committed(t, map[string]string{".toddignore": "notes/\n", "notes/old.md": "tracked\n", "calc.go": "package calc\n"})
	fixture.WriteFile(t, filepath.Join(root, "notes/new.md"), "untracked\n")

	tree, err := outcomes.Scan(git.Adapter{}, root)

	if got := slices.Sorted(maps.Keys(tree)); err != nil || !slices.Equal(got, []string{".toddignore", "calc.go"}) {
		t.Errorf("got %v (err %v), want .toddignore and calc.go", got, err)
	}
}
