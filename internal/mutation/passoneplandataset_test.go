package mutation

import (
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// Pass one plans a mutant against a passing data set by the data set's own
// name when its top-level test does not pass (#1622, roborev 2980): the
// top-level test's name would run its failing data set too, which detects
// every mutant.
func TestPassOnePlanPassingDataSet(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	unit := func(test string) lang.Unit {
		return lang.Unit{Package: ".", Test: test, Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}, Elapsed: time.Second}
	}
	cov := lang.CoverageMap{Units: []lang.Unit{unit("test_add/x"), unit("test_add/y")}, Packages: map[string]string{".": "."}}
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove"}
	c := runner.LoadConfig()
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, c, root, nil, SelectionFacts{Passing: []lang.UnitID{{".", "test_add/x"}}})

	run, _, problem := passOnePlan(git.Adapter{}, toy.Toy{}, c, root, map[string]string{}, ".", []lang.Mutant{m}, s.plannedMap())

	if problem != "" || len(run) != 1 || !reflect.DeepEqual(run[0].Tests, []string{"test_add/x"}) {
		t.Errorf("run %+v, problem %q; want m1 against test_add/x", run, problem)
	}
}
