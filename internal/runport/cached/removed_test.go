package cached

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A file gone from the tree changed, whatever its hash was, an empty one
// too: its package re-runs whole.
func TestStaleRemovedFileWithEmptyHash(t *testing.T) {
	t.Parallel()
	c := keptOfCalc()
	c.Tree.Files["README"] = ""
	now := keptOfCalc().Tree
	delete(now.Files, "README")

	stale, all := staleness.StaleThrough(c, now, "", nil)

	if want := []lang.Unit{{Package: "calc"}}; all || !slices.EqualFunc(stale, want, func(a, b lang.Unit) bool { return a.Package == b.Package && a.Test == b.Test }) {
		t.Errorf("stale %v, all %v; want %v", stale, all, want)
	}
}
