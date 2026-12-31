package covcache

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A package without tests that embeds a new data file has nothing to run
// again, but the file may be in its embeds: the nearest package runs whole,
// also when a unit of it lists the file's folder (#1528).
func TestStaleRunsTheNearestPackageBelowAnUntestedEmbeddingOne(t *testing.T) {
	was := covermap.Cache{
		Tree: covermap.Tree{Files: map[string]string{"m.s": "h", "e/e.s": "h", "e/n/n.s": "h", "e/n/data/x": "h"}},
		Map: lang.CoverageMap{
			Packages:  map[string]string{"m": ".", "m/e": "e", "m/e/n": "e/n"},
			Embedding: []string{"m/e"},
			Units: []lang.Unit{
				{Package: "m/e/n", Test: "TestLists", Read: &lang.Reads{Dirs: []string{"e/n/data"}}},
				{Package: "m/e/n", Test: "TestOther", Read: &lang.Reads{}},
			},
		},
	}
	now := covermap.Tree{Files: map[string]string{"m.s": "h", "e/e.s": "h", "e/n/n.s": "h", "e/n/data/x": "h", "e/n/data/y": "h"}}

	stale, _, all := staleness.StaleWith(was, now, "", nil, nil)

	if want := []lang.Unit{{Package: "m/e/n"}}; all || !reflect.DeepEqual(stale, want) {
		t.Errorf("stale %v, all %v; want %v", stale, all, want)
	}
}
