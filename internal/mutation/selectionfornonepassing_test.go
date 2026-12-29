package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// With the units that pass given and none of them the package's, the whole
// package is no test, which differs from every test (nil) (#1028, #1330):
// test_broken fails anyway and would detect every mutant.
func TestSelectionForWholePackageWithNoPassingUnitRunsNone(t *testing.T) {
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": add, "other/calc.toy": add})
	cov := lang.CoverageMap{Packages: map[string]string{".": ".", "other": "other"}, Units: []lang.Unit{
		{Package: ".", Test: "test_broken", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: "other", Test: "test_other", Elapsed: time.Second},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{Passing: []lang.UnitID{{"other", "test_other"}}})

	if got := s.For(".", []string{"add"}); got.Whole == "" || got.Tests == nil || len(got.Tests) != 0 {
		t.Errorf("got %#v, want the whole package as no test (empty, not nil)", got)
	}
}
