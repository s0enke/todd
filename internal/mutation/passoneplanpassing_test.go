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

// Pass one plans a mutant only against the covering tests its selection
// lets run (#1622): with Passing given, a covering unit that fails after
// the edit is not among them, as it would detect every mutant (#1028).
// Without Passing, every covering unit is.
func TestPassOnePlanPassing(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	unit := func(test string) lang.Unit {
		return lang.Unit{Package: ".", Test: test, Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}, Elapsed: time.Second}
	}
	cov := lang.CoverageMap{Units: []lang.Unit{unit("test_add"), unit("test_broken")}, Packages: map[string]string{".": "."}}
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove"}
	c := runner.LoadConfig()

	for _, tc := range []struct {
		passing []lang.UnitID
		want    []string
	}{
		{[]lang.UnitID{{".", "test_add"}}, []string{"test_add"}},
		{nil, []string{"test_add", "test_broken"}},
	} {
		s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, c, root, nil, SelectionFacts{Passing: tc.passing})
		run, _, problem := passOnePlan(git.Adapter{}, toy.Toy{}, c, root, map[string]string{}, ".", []lang.Mutant{m}, s.plannedMap())
		if problem != "" || len(run) != 1 || !reflect.DeepEqual(run[0].Tests, tc.want) {
			t.Errorf("passing %v: run %+v, problem %q; want m1 against %v", tc.passing, run, problem, tc.want)
		}
	}
}
