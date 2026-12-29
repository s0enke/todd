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

// After a red removal step, a unit the run left out may not build, so the
// selection does not choose it (#1270, #1362, roborev 906): only the units
// after names as passing.
func TestPassingSelectionOfAfterRedLeavesOutTheUnitsNotRun(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 2, To: 4}}},
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 2, To: 4}}},
	}}
	after := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{".", "test_add"}: true}}

	got := passingSelectionOf(&testruntest.Maps{A: testrun.MapA{Map: cov}}, toy.Toy{}, runner.Config{}, root, nil, after)(cov).For(".", []string{"add"})

	if !slices.Equal(got.Tests, []string{"test_add"}) {
		t.Errorf("tests %v, want only the passing test_add", got.Tests)
	}
}
