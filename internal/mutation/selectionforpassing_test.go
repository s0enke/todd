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

// With the units that pass given, only they are chosen (#1028, #1330): a
// test that fails anyway would detect every mutant. test_broken ran add but
// does not pass.
func TestSelectionForChoosesOnlyPassingUnits(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	ran := []lang.Block{{File: "calc.toy", From: 1, To: 3}}
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: ran},
		{Package: ".", Test: "test_broken", Elapsed: time.Second, Ran: ran},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{Passing: []lang.UnitID{{".", "test_add"}}})

	if got := s.For(".", []string{"add"}).Tests; !slices.Equal(got, []string{"test_add"}) {
		t.Errorf("tests %q, want only test_add", got)
	}
}
