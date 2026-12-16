package refactor

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// passingSeen is toy that keeps the tests of its last mutation run of only
// some tests, and runs none.
type passingSeen struct {
	toy.Toy
	tests *[]string
}

func (p passingSeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*p.tests = tests
	return nil, ""
}

// A removal step's mutation runs are the selection's choice among the
// units that pass after it (#1330): no unit ran add, so add's run is the
// whole package, which is its passing units, test_sub, and not no test.
func TestPassingMutatorOfRunsTheSelectionsTests(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 5, To: 7}}},
	}}
	var tests []string
	after := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{".", "test_sub"}: true}}

	_, _ = passingMutatorOf(passingSeen{tests: &tests}, runner.Config{}, root, after)(cov).Mutation(".", []string{"add"})

	if !slices.Equal(tests, []string{"test_sub"}) {
		t.Errorf("tests %v, want the passing test_sub", tests)
	}
}
