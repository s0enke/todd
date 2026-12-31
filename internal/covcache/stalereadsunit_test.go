package covcache

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A stale reader is the map's own unit, with what it ran and how long, not
// its name alone (#1528).
func TestStaleReaderIsTheMapsUnit(t *testing.T) {
	tree := func(data string) covermap.Tree {
		return covermap.Tree{Files: map[string]string{"p/p.s": "h", "p/data/x": data}}
	}
	reader := lang.Unit{
		Package: "m/p", Test: "TestReads", Elapsed: 2,
		Ran:  []lang.Block{{File: "p/p.s", From: 1, To: 1}},
		Read: &lang.Reads{Files: []string{"p/data/x"}},
	}
	was := covermap.Cache{
		Tree: tree("h"),
		Map:  lang.CoverageMap{Packages: map[string]string{"m/p": "p"}, Units: []lang.Unit{reader}},
	}

	stale, _, all := staleness.StaleWith(was, tree("h2"), "", nil, nil)

	if want := []lang.Unit{reader}; all || !reflect.DeepEqual(stale, want) {
		t.Errorf("stale %v, all %v; want %v", stale, all, want)
	}
}
