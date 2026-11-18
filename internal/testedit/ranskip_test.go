package testedit

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A test file the edited tests ran is skipped, and the files after it are
// still targets (#224): skipping one never ends the search.
func TestRanTargetsSkipsATestFileAndGoesOn(t *testing.T) {
	root := t.TempDir()
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	writeFile(t, filepath.Join(root, "calc.toy"), add)
	old := ". ./calc.toy\ntest_neg() {\n\t:\n}\n"
	writeFile(t, filepath.Join(root, "calc_test.toy"), old)
	cov := lang.CoverageMap{
		Packages: map[string]string{".": "."},
		Units: []lang.Unit{
			// The test file first: in the map RanBy builds, it then comes
			// first on most ranges.
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc_test.toy", From: 5, To: 5}, {File: "calc.toy", From: 2, To: 2}}},
		},
	}

	for range 20 { // map order is random
		targets, sources := RanTargets(toy.Toy{}, root, cov, "calc_test.toy", old+"test_add() {\n\tadd 2 3\n}\n")

		if !slices.Equal(targets["."].Funcs, []string{"add"}) || !maps.Equal(sources, map[string]string{"calc.toy": add}) {
			t.Fatalf("got %v, sources %q; want add, of calc.toy: what the added test_add ran besides its own file", targets, sources)
		}
	}
}
