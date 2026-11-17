package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// astrayReport is a toy mutation run whose report has one survivor in add
// whose diff does not apply.
type astrayReport struct{ lang.Language }

func (astrayReport) Mutation(string, []string) ([]string, string) {
	report := "survived calc.toy 2 \techo $(($1 * $2))\n"
	return []string{"sh", "-c", `printf %s "$1" > report`, "sh", report}, "report"
}

// A second pass that fails after a first that worked is a problem, never
// a pass without survivors.
func TestSurvivorsSecondPassFails(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n",
	})
	mutator := astrayReport{toy.Toy{}}

	left, problem := SurvivorsWith(toy.Toy{}, mutator, runner.LoadConfig(), root, nil, nil, map[string]cycle.Target{".": {Whole: true}}, func(lang.Mutant) bool { return true })

	if problem == "" {
		t.Errorf("survivors %v; want a problem: the second pass could not apply the mutant", left)
	}
}
