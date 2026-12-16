package refactor

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// mutatorRunSeen is toy that keeps the dirs of its mutation runs.
type mutatorRunSeen struct {
	toy.Toy
	dirs *[]string
}

func (m mutatorRunSeen) Mutation(dir string, funcs []string) ([]string, string) {
	*m.dirs = append(*m.dirs, dir)
	return m.Toy.Mutation(dir, funcs)
}

// A mutatorRun runs no test exactly when it has no mutator, as lostSinceOf
// said before #1362: no test passes after the edit (#1028).
func TestMutatorRunNoneIsNoMutator(t *testing.T) {
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}
	if !(mutatorRun{}).none(targets) {
		t.Errorf("no mutator runs a test, want none")
	}
	if (mutatorRun{toy.Toy{}}).none(targets) {
		t.Errorf("a mutator runs none, want its tests")
	}
}

// A mutatorRun's pass one is its mutator's mutation run (#1362).
func TestMutatorRunPassOneRunsItsMutator(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	var dirs []string
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: toy.Toy{}, Root: root}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}

	_, _ = mutatorRun{mutatorRunSeen{dirs: &dirs}}.passOne(targets, toy.Toy{}, c, root, map[string]string{}, func(lang.Mutant) bool { return true })

	if len(dirs) == 0 {
		t.Errorf("no run of the mutator, want its mutation run")
	}
}
