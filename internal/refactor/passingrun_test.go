package refactor

import (
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The last green's map has test_sub, which the edit deletes. The selection
// asks for the map of the tree with the edit and does not name it (#2128).
func TestPassingSelectionOfDropsATestThatTheTreeLacks(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	ranAdd := []lang.Block{{File: "calc.toy", From: 2, To: 4}}
	add, sub := lang.Unit{Package: ".", Test: "test_add", Ran: ranAdd}, lang.Unit{Package: ".", Test: "test_sub", Ran: ranAdd}
	packages := map[string]string{".": "."}
	files := map[string]string{"calc_test.toy": "test_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"}
	port := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: packages, Units: []lang.Unit{add}}}}

	got := passingSelectionOf(port, toy.Toy{}, runner.Config{}, root, files, judge.State{Result: lang.Green})(lang.CoverageMap{Packages: packages, Units: []lang.Unit{add, sub}}).For(".", []string{"add"})

	if !slices.Equal(got.Tests, []string{"test_add"}) {
		t.Errorf("tests %q, want only test_add", got.Tests)
	}
	if want := []testrun.MapQ{{Root: root, Files: files}}; !reflect.DeepEqual(port.Asked, want) {
		t.Errorf("asked %+v, want %+v", port.Asked, want)
	}
}

// A run without a target makes no selection, so it asks for no map (#2128).
// With one it says that no unit passes, as its selection does.
func TestPassingRunMakesItsSelectionForATargetOnly(t *testing.T) {
	made := 0
	r := passingRun{vcs: git.Adapter{}, sel: func() mutation.Selection {
		made++
		return mutation.BoundSelection(testruntest.MapOf(lang.CoverageMap{}), toy.Toy{}, runner.Config{}, "", nil, mutation.SelectionFacts{Passing: []lang.UnitID{}})
	}}

	none := r.none(nil)
	missed, problem := r.passOne(nil, toy.Toy{}, runner.Config{}, "", nil, nil)

	if none || missed != nil || problem != "" || made != 0 {
		t.Errorf("without a target: none %v, missed %v, problem %q, %d selections; want none of them", none, missed, problem, made)
	}
	if !r.none(map[string]cycle.Target{".": {}}) || made != 1 {
		t.Errorf("with a target: not none, or %d selections; want none by one selection", made)
	}
}
