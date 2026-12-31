package refactor

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// selectionRunSeen is toy that keeps the tests of its mutation runs of
// only some tests.
type selectionRunSeen struct {
	toy.Toy
	runs *[][]string
}

func (s selectionRunSeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*s.runs = append(*s.runs, tests)
	return s.Toy.TestsMutation(dir, funcs, tests, limit)
}

var selectionRunMap = lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
	{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 2, To: 4}}},
}}

// A selectionRun runs no test when its selection passes none (#1362,
// #1028, roborev 912): no test passes after the edit.
func TestSelectionRunNoneIsPassesNone(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}
	none := mutation.BoundSelection(testruntest.MapOf(selectionRunMap), toy.Toy{}, runner.Config{}, root, nil, mutation.SelectionFacts{Passing: []lang.UnitID{}})
	if !(selectionRun{s: none, vcs: git.Adapter{}, broker: runwire.Broker}).none(targets) {
		t.Errorf("no passing unit runs a test, want none")
	}
	passing := mutation.BoundSelection(testruntest.MapOf(selectionRunMap), toy.Toy{}, runner.Config{}, root, nil, mutation.SelectionFacts{Passing: []lang.UnitID{{".", "test_add"}}})
	if (selectionRun{s: passing, vcs: git.Adapter{}, broker: runwire.Broker}).none(targets) {
		t.Errorf("a passing test_add runs none, want it")
	}
}

// A selectionRun's pass one runs its selection's choice (#1362).
func TestSelectionRunPassOneRunsTheChoice(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	var runs [][]string
	l := selectionRunSeen{runs: &runs}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}
	s := mutation.BoundSelection(testruntest.MapOf(selectionRunMap), l, c, root, nil, mutation.SelectionFacts{})

	_, _ = selectionRun{s: s, vcs: git.Adapter{}, broker: runwire.Broker}.passOne(targets, l, c, root, map[string]string{}, func(lang.Mutant) bool { return true })

	if len(runs) == 0 || !slices.Equal(runs[0], []string{"test_add"}) {
		t.Errorf("runs of %q, want the first of test_add", runs)
	}
}
