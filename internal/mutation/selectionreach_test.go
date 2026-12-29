package mutation

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The root package has no reach dirs (#1389), also when the map knows what
// its tests read; another package in the same state has its own.
func TestReachDirsAreNilForTheRootPackageAlone(t *testing.T) {
	test := "test_one() {\n\t:\n}\n"
	root := fixture.Committed(t, map[string]string{"calc_test.toy": test, "lib/lib_test.toy": test})
	s := BoundSelection(testruntest.MapOf(lang.CoverageMap{
		Packages: map[string]string{"example": ".", "example/lib": "lib"},
		Units:    []lang.Unit{{Package: "example", Test: "test_one", Read: &lang.Reads{}}, {Package: "example/lib", Test: "test_one", Read: &lang.Reads{}}},
	}), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{Reach: map[string]map[string]bool{".": {".": true}, "lib": {"lib": true}}})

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
	u := lang.Unit{Package: ".", Test: "test_both", Ran: []lang.Block{
		{File: "other/other.toy", From: 1, To: 3},
		{File: "calc.toy", From: 1, To: 3},
	}}

	for range 64 {
		s := BoundSelection(testruntest.MapOf(lang.CoverageMap{}), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{}) // a new one each time: it keeps what a unit ran (#2135)
		if !s.ranFuncs(u, ".", []string{"add"}) {
			t.Fatal("the unit did not run add, want it to: it ran calc.toy's")
		}
	}
}

// readsFuncs is the toy that counts how often it reads the functions of a file.
type readsFuncs struct {
	toy.Toy
	reads *int
}

func (r readsFuncs) ChangedFuncs(src []byte, lines map[int]bool) ([]string, error) {
	*r.reads++
	return r.Toy.ChangedFuncs(src, lines)
}

// A selection is asked for each function of a package in turn. It reads the
// functions that a unit ran once, not once for each question (#2135).
func TestForReadsWhatAUnitRanOnce(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"})
	reads := 0
	s := BoundSelection(testruntest.MapOf(lang.CoverageMap{
		Packages: map[string]string{"example": "."},
		Units: []lang.Unit{
			{Package: "example", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
			{Package: "example", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
		},
	}), readsFuncs{reads: &reads}, runner.Config{}, root, nil, SelectionFacts{})

	for f, want := range map[string]string{"add": "test_add", "sub": "test_sub"} {
		if got := s.For(".", []string{f}).Tests; !slices.Equal(got, []string{want}) {
			t.Errorf("the tests of %s are %v, want %s", f, got, want)
		}
	}

	if reads != 2 {
		t.Errorf("the functions of a file were read %d times, want 2: once for each unit", reads)
	}
}
