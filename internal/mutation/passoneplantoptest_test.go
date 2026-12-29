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

// Pass one plans a mutant against data sets by their top-level test's name
// when that test passes, or every unit may run (#1094, #1622): the name the
// selection runs them by.
func TestPassOnePlanTopLevelName(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	unit := func(test string) lang.Unit {
		return lang.Unit{Package: ".", Test: test, Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}, Elapsed: time.Second}
	}
	cov := lang.CoverageMap{Units: []lang.Unit{unit("test_add/x"), unit("test_add/y")}, Packages: map[string]string{".": "."}}
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove"}
	c := runner.LoadConfig()

	for _, passing := range [][]lang.UnitID{{{".", "test_add"}}, nil} {
		s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, c, root, nil, SelectionFacts{Passing: passing})
		run, _, problem := passOnePlan(git.Adapter{}, toy.Toy{}, c, root, map[string]string{}, ".", []lang.Mutant{m}, s.plannedMap())
		if problem != "" || len(run) != 1 || !reflect.DeepEqual(run[0].Tests, []string{"test_add"}) {
			t.Errorf("passing %v: run %+v, problem %q; want m1 against test_add", passing, run, problem)
		}
	}
}
