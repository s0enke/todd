package refactor

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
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

// A selectionRun runs no test when every target's choice is empty, not
// nil (#1362, #1028): no test passes after the edit.
func TestSelectionRunNoneIsEveryChoiceEmpty(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}
	none := mutation.NewSelection(toy.Toy{}, runner.Config{}, root, mutation.SelectionFacts{Map: selectionRunMap, Passing: []lang.UnitID{}})
	if !(selectionRun{none}).none(targets) {
		t.Errorf("no passing unit runs a test, want none")
	}
	passing := mutation.NewSelection(toy.Toy{}, runner.Config{}, root, mutation.SelectionFacts{Map: selectionRunMap, Passing: []lang.UnitID{{".", "test_add"}}})
	if (selectionRun{passing}).none(targets) {
		t.Errorf("a passing test_add runs none, want it")
	}
	every := mutation.NewSelection(toy.Toy{}, runner.Config{}, root, mutation.SelectionFacts{Map: selectionRunMap})
	if (selectionRun{every}).none(map[string]cycle.Target{".": {Funcs: []string{"sub"}}}) { // no unit ran sub: the whole package, nil
		t.Errorf("a selection of every test runs none, want them")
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
	s := mutation.NewSelection(l, c, root, mutation.SelectionFacts{Map: selectionRunMap})

	_, _ = selectionRun{s}.passOne(targets, l, c, root, map[string]string{}, func(lang.Mutant) bool { return true })

	if len(runs) == 0 || !slices.Equal(runs[0], []string{"test_add"}) {
		t.Errorf("runs of %q, want the first of test_add", runs)
	}
}
