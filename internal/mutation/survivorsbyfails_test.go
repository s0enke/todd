package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// survivorsByFailing is toy without TestsMutation, whose mutation run fails.
type survivorsByFailing struct{ lang.Language }

func (survivorsByFailing) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", "exit 3"}, "report"
}

// SurvivorsBy gives pass one's problem, with no survivors (#1362).
func TestSurvivorsByGivesPassOnesProblem(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	l := survivorsByFailing{toy.Toy{}}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}

	left, problem := SurvivorsBy(runwire.Broker, git.Adapter{}, l, BoundSelection(testruntest.MapOf(lang.CoverageMap{}), l, c, root, nil, SelectionFacts{}), c, root, nil, nil, targets, func(lang.Mutant) bool {
		return true
	})

	if problem == "" || left != nil {
		t.Errorf("survivors %v, problem %q; want pass one's problem", left, problem)
	}
}
