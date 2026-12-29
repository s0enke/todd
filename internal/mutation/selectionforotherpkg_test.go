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

// A test the edit adds in another package is not one a mutation run of
// "." can run (#477, #1330): only test_add is chosen, not other's test_new.
func TestSelectionForLeavesOutTestsEditedInAnotherPackage(t *testing.T) {
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	test := ". ../calc.toy\ntest_other() {\n\tadd 1 1\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": add, "other/other_test.toy": test})
	cov := lang.CoverageMap{Packages: map[string]string{".": ".", "other": "other"}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: "other", Test: "test_other", Elapsed: time.Second},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, map[string]string{"other/other_test.toy": test + "test_new() {\n\tadd 1 1\n}\n"}, SelectionFacts{File: "other/other_test.toy", Content: test + "test_new() {\n\tadd 1 1\n}\n"})

	if got := s.For(".", []string{"add"}); !slices.Equal(got.Tests, []string{"test_add"}) {
		t.Errorf("got %+v, want only test_add", got)
	}
}
