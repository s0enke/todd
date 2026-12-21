package mutation

import (
	"sync/atomic"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// TestSurvivorsPass2RunsTheAdapterNotTheMutationWrapper through SurvivorsBy
// (#1362): only the mutation run goes through the selection's mutator, so
// pass 2's runs still stop at the first failing test (Q80).
func TestSurvivorsByPass2RunsTheAdapterNotTheMutationWrapper(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n",
	})
	l, c := firstFailures{n: &atomic.Int32{}}, runner.LoadConfig()

	_, problem := SurvivorsBy(base.MapsFor, base.Kept, git.Adapter{}, l, plainSelection(hiding{l}, c, root), c, root, map[string]string{}, nil, map[string]cycle.Target{".": {Whole: true}}, func(lang.Mutant) bool { return true })

	if problem != "" || l.n.Load() == 0 {
		t.Errorf("problem %q, %d pass 2 runs that stop at the first failure; want some", problem, l.n.Load())
	}
}

// TestSurvivorsSecondPassFails and TestSurvivorsMutationRunFails through
// SurvivorsBy (#1362): a mutation run that fails, or a second pass that
// fails after a first that worked, is a problem, never a pass without
// survivors.
func TestSurvivorsByPassFails(t *testing.T) {
	for _, tc := range []struct {
		name    string
		mutator lang.Language
	}{
		{"second pass", astrayReport{toy.Toy{}}},
		{"mutation run", failingTool{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n",
			})
			c := runner.LoadConfig()

			left, problem := SurvivorsBy(base.MapsFor, base.Kept, git.Adapter{}, toy.Toy{}, plainSelection(tc.mutator, c, root), c, root, nil, nil, map[string]cycle.Target{".": {Whole: true}}, func(lang.Mutant) bool { return true })

			if problem == "" {
				t.Errorf("survivors %v; want a problem", left)
			}
		})
	}
}
