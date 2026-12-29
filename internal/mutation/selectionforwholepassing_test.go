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

// With the units that pass given, the whole package is only its passing
// units (#1028, #1330): test_broken, the one unit that ran add, fails anyway
// and would detect every mutant. test_ok passes and is the package's; the
// passing test_other is another package's.
func TestSelectionForWholePackageRunsOnlyPassingUnits(t *testing.T) {
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": add, "other/calc.toy": add})
	cov := lang.CoverageMap{Packages: map[string]string{".": ".", "other": "other"}, Units: []lang.Unit{
		{Package: ".", Test: "test_broken", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: ".", Test: "test_ok", Elapsed: time.Second},
		{Package: "other", Test: "test_other", Elapsed: time.Second},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{Passing: []lang.UnitID{{".", "test_ok"}, {"other", "test_other"}}})

	if got := s.For(".", []string{"add"}); got.Whole == "" || !slices.Equal(got.Tests, []string{"test_ok"}) {
		t.Errorf("got %+v, want the whole package as only test_ok", got)
	}
}
