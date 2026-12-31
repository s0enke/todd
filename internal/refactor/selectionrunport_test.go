package refactor

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
	"github.com/s0enke/todd/internal/vcs"
)

// askedPort is a VCS port that ignores no file and counts the IgnoredBy
// questions it gets; any other question panics.
type askedPort struct {
	vcs.VCS
	asked *int
}

func (p askedPort) IgnoredBy(root, patterns string) map[string]bool {
	*p.asked++
	return nil
}

// A selectionRun's pass one asks its own port (#1686, roborev 2482).
func TestSelectionRunPassOneAsksItsPort(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: toy.Toy{}, Root: root}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}
	s := mutation.BoundSelection(testruntest.MapOf(selectionRunMap), toy.Toy{}, c, root, nil, mutation.SelectionFacts{})
	asked := 0

	_, _ = selectionRun{s: s, vcs: askedPort{asked: &asked}, broker: runwire.Broker}.passOne(targets, toy.Toy{}, c, root, map[string]string{}, func(lang.Mutant) bool { return true })

	if asked == 0 {
		t.Errorf("the port was never asked, want pass one to ask it")
	}
}
