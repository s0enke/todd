package mutation

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// The root package has no reach dirs (#1389), also when the map's tree has
// its tests as they are now; another package in the same state has its own.
func TestReachDirsAreNilForTheRootPackageAlone(t *testing.T) {
	test := "test_one() {\n\t:\n}\n"
	root := fixture.Committed(t, map[string]string{"calc_test.toy": test, "lib/lib_test.toy": test})
	hash := covcache.FileHash([]byte(test))
	s := NewSelection(toy.Toy{}, runner.Config{}, root, SelectionFacts{
		Map:     lang.CoverageMap{Packages: map[string]string{"example": ".", "example/lib": "lib"}},
		Reach:   map[string]map[string]bool{".": {".": true}, "lib": {"lib": true}},
		MapTree: map[string]string{"calc_test.toy": hash, "lib/lib_test.toy": hash},
	})

	if got := s.reachDirs("."); got != nil {
		t.Errorf("the root package's reach dirs are %v, want nil", got)
	}
	if got, want := s.reachDirs("lib"), map[string]bool{"lib": true}; !maps.Equal(got, want) {
		t.Errorf("lib's reach dirs are %v, want %v", got, want)
	}
}

// A unit that ran a file of another dir beside the package's ran the
// package's funcs, whichever file comes first: the files come from a map,
// in random order, so one call can miss a loop that ends at the other
// dir's file.
func TestRanFuncsLooksPastAnotherDirsFile(t *testing.T) {
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": add, "other/other.toy": add})
	s := NewSelection(toy.Toy{}, runner.Config{}, root, SelectionFacts{})
	u := lang.Unit{Package: ".", Test: "test_both", Ran: []lang.Block{
		{File: "other/other.toy", From: 1, To: 3},
		{File: "calc.toy", From: 1, To: 3},
	}}

	for range 64 {
		if !s.ranFuncs(u, ".", []string{"add"}) {
			t.Fatal("the unit did not run add, want it to: it ran calc.toy's")
		}
	}
}
