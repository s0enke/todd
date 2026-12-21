package refactor

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// askedPort is the Git adapter that counts the questions it gets.
type askedPort struct {
	git.Adapter
	asked *int
}

func (p askedPort) IgnoredBy(root, patterns string) map[string]bool {
	*p.asked++
	return p.Adapter.IgnoredBy(root, patterns)
}

// A selectionRun's pass one asks its own port (#1686, roborev 2482).
func TestSelectionRunPassOneAsksItsPort(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: toy.Toy{}, Root: root}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}
	s := mutation.NewSelection(toy.Toy{}, c, root, mutation.SelectionFacts{Map: selectionRunMap})
	asked := 0

	_, _ = selectionRun{s: s, vcs: askedPort{asked: &asked}}.passOne(targets, toy.Toy{}, c, root, map[string]string{}, func(lang.Mutant) bool { return true })

	if asked == 0 {
		t.Errorf("the port was never asked, want pass one to ask it")
	}
}
