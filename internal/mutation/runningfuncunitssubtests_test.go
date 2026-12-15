package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// subtestUnitsSeen is toy, keeping the tests its mutation run gets.
type subtestUnitsSeen struct {
	toy.Toy
	tests *[]string
}

func (l subtestUnitsSeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*l.tests = tests
	return l.Toy.TestsMutation(dir, funcs, tests, limit)
}

// A test the map knows by its subtests' units is known by them (#1319):
// test_sub's subtests ran only sub, so a run of add's mutants does not run
// it.
func TestRunningFuncUnitsKnowsATestByItsSubtests(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: ".", Test: "test_sub/x", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
		{Package: ".", Test: "test_subtle", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
	}}
	var tests []string
	l := RunningFuncUnits(subtestUnitsSeen{tests: &tests}, root, []lang.UnitID{{".", "test_add"}, {".", "test_sub"}}, cov, 15*time.Minute)

	l.Mutation(".", []string{"add"})

	if want := []string{"test_add"}; !slices.Equal(tests, want) {
		t.Errorf("tests %q, want %q", tests, want)
	}
}
