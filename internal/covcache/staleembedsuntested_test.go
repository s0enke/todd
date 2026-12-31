package covcache

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// An embedding package without tests has nothing to run again (#1528): a
// data file that comes under a nested package runs only that one whole. A
// run of the embedding package would find no test, which denies a test edit.
func TestStaleSkipsAnEmbeddingPackageWithoutTests(t *testing.T) {
	was := covermap.Cache{
		Tree: covermap.Tree{Files: map[string]string{"m.s": "h", "e/e.s": "h", "e/n/n.s": "h", "e/n/data/x": "h"}},
		Map: lang.CoverageMap{
			Packages:  map[string]string{"m": ".", "m/e": "e", "m/e/n": "e/n"},
			Embedding: []string{"m/e"},
			Units:     []lang.Unit{{Package: "m/e/n", Test: "TestN", Read: &lang.Reads{}}},
		},
	}
	now := covermap.Tree{Files: map[string]string{"m.s": "h", "e/e.s": "h", "e/n/n.s": "h", "e/n/data/x": "h", "e/n/data/y": "h"}}

	stale, _, all := staleness.StaleWith(was, now, "", nil, nil)

	if want := []lang.Unit{{Package: "m/e/n"}}; all || !reflect.DeepEqual(stale, want) {
		t.Errorf("stale %v, all %v; want %v", stale, all, want)
	}
}
