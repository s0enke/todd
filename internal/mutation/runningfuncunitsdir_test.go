package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// dirSeen is toy, keeping the tests its mutation run gets.
type dirSeen struct {
	toy.Toy
	tests *[]string
}

func (l dirSeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*l.tests = tests
	return l.Toy.TestsMutation(dir, funcs, tests, limit)
}

// A function's run counts only lines of its own dir (#1319): test_sub ran
// another dir's add, not this one's, so a run of this dir's add does not
// run it.
func TestRunningFuncUnitsCountsOnlyTheDirsLines(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod, "other/calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}, {File: "other/calc.toy", From: 1, To: 3}}},
	}}
	var tests []string
	l := RunningFuncUnits(dirSeen{tests: &tests}, root, []lang.UnitID{{".", "test_add"}, {".", "test_sub"}}, cov, 15*time.Minute)

	l.Mutation(".", []string{"add"})

	if want := []string{"test_add"}; !slices.Equal(tests, want) {
		t.Errorf("tests %q, want %q", tests, want)
	}
}
