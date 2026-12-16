package refactor

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A removal step's run of every function (nil funcs) runs every unit that
// passes after it (#1330, #1360): test_sub, which ran only sub, too, and
// not test_add, which fails after it.
func TestPassingMutatorOfRunsEveryPassingUnitForTheWholePackage(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 2, To: 4}}},
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 5, To: 7}}},
	}}
	var tests []string
	after := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{".", "test_add"}: false, {".", "test_sub"}: true}}

	_, _ = passingMutatorOf(passingSeen{tests: &tests}, runner.Config{}, root, after)(cov).Mutation(".", nil)

	if !slices.Equal(tests, []string{"test_sub"}) {
		t.Errorf("tests %v, want every passing unit: test_sub", tests)
	}
}
