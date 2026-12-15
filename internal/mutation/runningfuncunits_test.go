package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// funcsSeen is toy, keeping the tests its mutation run gets.
type funcsSeen struct {
	toy.Toy
	tests *[]string
}

func (l funcsSeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*l.tests = tests
	return l.Toy.TestsMutation(dir, funcs, tests, limit)
}

// A function's run selects the units whose map ran one of its lines, plus
// the units the map does not know (#1319): test_sub ran only sub, so a run
// of add's mutants does not run it.
func TestRunningFuncUnitsSelectsByTheFuncsLines(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
	}}
	var tests []string
	units := []lang.UnitID{{".", "test_add"}, {".", "test_sub"}, {".", "test_new"}}
	l := RunningFuncUnits(funcsSeen{tests: &tests}, root, units, cov, 15*time.Minute)

	l.Mutation(".", []string{"add"})

	if want := []string{"test_add", "test_new"}; !slices.Equal(tests, want) {
		t.Errorf("tests %q, want %q", tests, want)
	}
}
