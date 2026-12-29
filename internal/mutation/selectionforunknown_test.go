package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A passing unit the map does not know (one added since the map) may run
// funcs, so it is chosen (#1319, #1330): test_new, of this package, and
// test_elsewhere, of a package the map does not know; not test_other, of a
// package the run of "." cannot run, nor test_idle, which the map knows ran
// no add.
func TestSelectionForChoosesPassingUnitsTheMapDoesNotKnow(t *testing.T) {
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": add, "other/calc.toy": add})
	cov := lang.CoverageMap{Packages: map[string]string{".": ".", "other": "other"}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: ".", Test: "test_idle", Elapsed: time.Second},
		{Package: "other", Test: "test_known", Elapsed: time.Second, Ran: []lang.Block{{File: "other/calc.toy", From: 1, To: 3}}},
	}}
	passing := []lang.UnitID{{".", "test_add"}, {".", "test_idle"}, {".", "test_new"}, {"elsewhere", "test_elsewhere"}, {"other", "test_other"}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{Passing: passing})

	if got := s.For(".", []string{"add"}).Tests; !slices.Equal(got, []string{"test_add", "test_elsewhere", "test_new"}) {
		t.Errorf("tests %q, want test_add, test_elsewhere and test_new", got)
	}
}
