package cached

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/staleness"
)

// A package of the map whose dir has no file in the tree now runs no more
// (#823): go test fails on a package that is gone, and the map may be one
// from before it went.
func TestStaleLeavesOutAGonePackage(t *testing.T) {
	was := keptOfCalc()
	was.Map.Unseen = []string{"README"} // with no standing answer, its change re-runs nothing (#920)
	was.Map.Packages["calc/gone"] = "gone"
	now := keptOfCalc().Tree
	now.Files["README"] = "r2"
	now.Files["gone/deep/notes.txt"] = "n1" // a file below the gone dir: calc/gone re-runs whole by the nearest-dir rule

	stale, all := staleness.StaleThrough(was, now, "", nil)

	var got []string
	for _, u := range stale {
		got = append(got, u.Package+":"+u.Test)
	}
	slices.Sort(got)
	if want := []string(nil); all || !slices.Equal(got, want) {
		t.Errorf("stale %v, all %v; want %v", got, all, want)
	}
}
