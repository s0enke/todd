package refactor

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The last green's map has a package whose only test file is deleted since.
// The selection gets the package's dir from that map and does not name its
// test for another package (#2128).
func TestPassingSelectionOfDropsATestOfADeletedPackage(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	add := lang.Unit{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 4}}}
	green := lang.CoverageMap{Packages: map[string]string{".": ".", "e2e": "e2e"}, Units: []lang.Unit{add, {Package: "e2e", Test: "test_e2e"}}}
	port := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{add}}}}

	got := passingSelectionOf(port, toy.Toy{}, runner.Config{}, root, nil, judge.State{Result: lang.Green})(green).For(".", []string{"add"})

	if !slices.Equal(got.Tests, []string{"test_add"}) {
		t.Errorf("tests %q, want only test_add", got.Tests)
	}
}
