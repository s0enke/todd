package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// outsideSeen is toy, keeping the tests its mutation run gets.
type outsideSeen struct {
	toy.Toy
	tests *[]string
}

func (l outsideSeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*l.tests = tests
	return l.Toy.TestsMutation(dir, funcs, tests, limit)
}

// A unit that ran a line outside any function ran the whole package as far
// as the language can tell (ChangedFuncs' nil), so a function's run keeps it
// (#1319): test_init ran X=1.
func TestRunningFuncUnitsKeepsAUnitThatRanOutsideAFunction(t *testing.T) {
	prod := "X=1\nadd() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_init", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 1}}},
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 5, To: 7}}},
	}}
	var tests []string
	l := RunningFuncUnits(outsideSeen{tests: &tests}, root, []lang.UnitID{{".", "test_init"}, {".", "test_sub"}}, cov, 15*time.Minute)

	l.Mutation(".", []string{"add"})

	if want := []string{"test_init"}; !slices.Equal(tests, want) {
		t.Errorf("tests %q, want %q", tests, want)
	}
}
