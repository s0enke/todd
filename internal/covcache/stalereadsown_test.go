package covcache

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// The readers of a changed data file are enough only if one is of the file's
// own package and each unit of that package says what it read (#1528): p has
// a unit that does not, and r's file has a reader in q alone.
func TestStaleReadersOfTheOwnPackage(t *testing.T) {
	tree := func(data string) covermap.Tree {
		return covermap.Tree{Files: map[string]string{"p/p.s": "h", "q/q.s": "h", "r/r.s": "h", "p/data/x": data, "r/data/x": data}}
	}
	was := covermap.Cache{
		Tree: tree("h"),
		Map: lang.CoverageMap{
			Packages: map[string]string{"m/p": "p", "m/q": "q", "m/r": "r"},
			Units: []lang.Unit{
				{Package: "m/p", Test: "TestReads", Read: &lang.Reads{Files: []string{"p/data/x"}}},
				{Package: "m/p", Test: "TestSilent"},
				{Package: "m/q", Test: "TestFar", Read: &lang.Reads{Files: []string{"r/data/x"}}},
				{Package: "m/r", Test: "TestNone", Read: &lang.Reads{}},
			},
		},
	}

	stale, _, all := staleness.StaleWith(was, tree("h2"), "", nil, nil)

	var got []string
	for _, u := range stale {
		got = append(got, u.Package+":"+u.Test)
	}
	if want := []string{"m/p:", "m/q:TestFar", "m/r:"}; all || !slices.Equal(slices.Sorted(slices.Values(got)), want) {
		t.Errorf("stale %v, all %v; want %v", got, all, want)
	}
}
