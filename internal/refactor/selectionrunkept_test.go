package refactor

import (
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A selectionRun's pass one keeps the map that its helper asks for in its own
// store (#1727).
func TestSelectionRunPassOneKeepsTheMapInItsStore(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	l := lastGreenPassOne{mu: &sync.Mutex{}, runs: new(int)}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, Cache: t.TempDir(), PassOne: true}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}
	s := mutation.BoundSelection(testruntest.MapOf(selectionRunMap), l, c, root, nil, mutation.SelectionFacts{})
	kept := &testruntest.KeptMaps{}

	_, _ = selectionRun{s: s, vcs: git.Adapter{}, broker: runwire.WiredBroker{Kept: kept}}.passOne(targets, l, c, root, map[string]string{}, func(lang.Mutant) bool { return true })

	if _, ok := kept.Latest(root); !ok {
		t.Errorf("no map in the store of the selectionRun, want the one that pass one asked for")
	}
}
