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

// A test the edit changes is chosen only if it passes, with the units that
// pass given (#1330): test_add, which the edit breaks, would detect every
// mutant.
func TestSelectionForChoosesOnlyPassingEditedTests(t *testing.T) {
	test := func(check string) string {
		return ". ./calc.toy\ntest_add() {\n\t" + check + "\n}\ntest_other() {\n\tadd 1 1\n}\n"
	}
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": test(`[ "$(add 2 3)" = 5 ]`)})
	ran := []lang.Block{{File: "calc.toy", From: 1, To: 3}}
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: ran},
		{Package: ".", Test: "test_other", Elapsed: time.Second, Ran: ran},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, map[string]string{"calc_test.toy": test(`[ "$(add 2 3)" = 6 ]`)}, SelectionFacts{File: "calc_test.toy", Content: test(`[ "$(add 2 3)" = 6 ]`), Passing: []lang.UnitID{{".", "test_other"}}})

	if got := s.For(".", []string{"add"}).Tests; !slices.Equal(got, []string{"test_other"}) {
		t.Errorf("tests %q, want only test_other", got)
	}
}
