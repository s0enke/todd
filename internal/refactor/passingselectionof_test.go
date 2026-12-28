package refactor

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A removal step's selection chooses among the units that pass after it
// (#1362): no unit ran add, so add's choice is the whole package's
// passing units, test_sub.
func TestPassingSelectionOfChoosesThePassingUnits(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 5, To: 7}}},
	}}
	after := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{".", "test_sub"}: true}}

	got := passingSelectionOf(&testruntest.Maps{A: testrun.MapA{Map: cov}}, toy.Toy{}, runner.Config{}, root, nil, after)(cov).For(".", []string{"add"})

	if !slices.Equal(got.Tests, []string{"test_sub"}) {
		t.Errorf("tests %v, want the passing test_sub", got.Tests)
	}
}

// With no unit passing after a removal step, the selection chooses no
// test (#1362, #1028): an empty choice, not nil, which would run them all.
func TestPassingSelectionOfChoosesNoneWithNonePassing(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 2, To: 4}}},
	}}
	after := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{".", "test_add"}: false}}

	got := passingSelectionOf(&testruntest.Maps{A: testrun.MapA{Map: cov}}, toy.Toy{}, runner.Config{}, root, nil, after)(cov).For(".", []string{"add"})

	if got.Tests == nil || len(got.Tests) != 0 {
		t.Errorf("tests %#v, want none, not nil", got.Tests)
	}
}
