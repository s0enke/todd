package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// wholeSeen is toy, keeping the tests its mutation run gets.
type wholeSeen struct {
	toy.Toy
	tests *[]string
}

func (l wholeSeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*l.tests = tests
	return l.Toy.TestsMutation(dir, funcs, tests, limit)
}

// A run of the whole package (no funcs) runs every unit (#1319).
func TestRunningFuncUnitsRunsEveryUnitForTheWholePackage(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
	}}
	var tests []string
	l := RunningFuncUnits(wholeSeen{tests: &tests}, root, []lang.UnitID{{".", "test_add"}, {".", "test_sub"}}, cov, 15*time.Minute)

	l.Mutation(".", nil)

	if want := []string{"test_add", "test_sub"}; !slices.Equal(tests, want) {
		t.Errorf("tests %q, want %q", tests, want)
	}
}
