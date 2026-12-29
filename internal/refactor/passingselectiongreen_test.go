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

// After a green removal step, the affected run left out units that ran no
// changed code: they pass, as at the last green, so the selection chooses
// them too (#1270, #1362), but not a unit that failed there (roborev 704).
func TestPassingSelectionOfAfterGreenChoosesTheUnitsLeftOut(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 2, To: 4}}},
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 2, To: 4}}},
		{Package: ".", Test: "test_mul", Elapsed: time.Second, Failed: true, Ran: []lang.Block{{File: "calc.toy", From: 2, To: 4}}},
	}}
	after := judge.State{Result: lang.Green, Units: map[lang.UnitID]bool{{".", "test_add"}: true}}

	got := passingSelectionOf(&testruntest.Maps{A: testrun.MapA{Map: cov}}, toy.Toy{}, runner.Config{}, root, nil, after)(cov).For(".", []string{"add"})

	if !slices.Equal(got.Tests, []string{"test_add", "test_sub"}) {
		t.Errorf("tests %v, want test_add and test_sub, which the affected run left out", got.Tests)
	}
}
