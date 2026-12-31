package covcache

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// No package of the map runs a test file outside each package's dir, so
// another binding in it, with the same content, makes no test stale (#2231).
func TestStaleBindingsOfAFileInNoPackage(t *testing.T) {
	tree := func(path string) covermap.Tree {
		return covermap.Tree{
			Files:    map[string]string{"b/b_test.go": "1"},
			Tests:    map[string]covermap.TestFile{"b/b_test.go": {Tests: map[string]string{"TestB": "b"}}},
			Bindings: lang.Bindings{"b/b_test.go": {"TestB": {{Name: "F", Path: path}}}},
		}
	}
	kept := covermap.Cache{Tree: tree("m/good"), Map: lang.CoverageMap{Packages: map[string]string{"m/a": "a"}, Units: []lang.Unit{{Package: "m/a", Test: "TestA"}}}}

	stale, all := staleness.StaleThrough(kept, tree("m/bad"), "", nil)

	if len(stale) != 0 || all {
		t.Errorf("got %v (all: %v), want none", stale, all)
	}
}
