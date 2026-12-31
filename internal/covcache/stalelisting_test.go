package covcache

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A new file in a dir both trees have changes the listing of that dir alone:
// a unit that lists the dir above does not re-run (#1528).
func TestStaleReadsNotOfTheListingAbove(t *testing.T) {
	was := covermap.Cache{
		Tree: covermap.Tree{Files: map[string]string{"p/p.s": "h", "q/q.s": "h", "p/testdata/a": "h"}},
		Map: lang.CoverageMap{
			Packages: map[string]string{"m/p": "p", "m/q": "q"},
			Units: []lang.Unit{
				{Package: "m/p", Test: "TestAbove", Read: &lang.Reads{Dirs: []string{"p"}}},
				{Package: "m/p", Test: "TestLists", Read: &lang.Reads{Dirs: []string{"p/testdata"}}},
			},
		},
	}
	now := covermap.Tree{Files: map[string]string{"p/p.s": "h", "q/q.s": "h", "p/testdata/a": "h", "p/testdata/b": "h"}}

	stale, _, all := staleness.StaleWith(was, now, "", nil, nil)

	if all || len(stale) != 1 || stale[0].Test != "TestLists" {
		t.Errorf("stale %v, all %v; want TestLists alone", stale, all)
	}
}
