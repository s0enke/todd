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

// noMap is the port's answer for a tree that does not build.
var noMap = testrun.MapA{Problem: "the coverage run failed (exit 1)"}

// A red removal step can leave a tree that does not build, which has no map.
// The last green's map says of which package each passing test is (#2128):
// test_add of b passes, but the run of a would run a's own, which fails and
// would seem to detect every mutant.
func TestPassingSelectionOfWithoutAMapNamesOnlyThePackagesOwnTests(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a/calc.toy": toyCalc, "b/calc.toy": toyCalc})
	unit := func(pkg, test string) lang.Unit {
		return lang.Unit{Package: pkg, Test: test, Ran: []lang.Block{{File: pkg + "/calc.toy", From: 2, To: 4}}}
	}
	green := lang.CoverageMap{Packages: map[string]string{"a": "a", "b": "b"}, Units: []lang.Unit{unit("a", "test_add"), unit("a", "test_more"), unit("b", "test_add")}}
	after := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{"a", "test_add"}: false, {"a", "test_more"}: true, {"b", "test_add"}: true}}

	got := passingSelectionOf(&testruntest.Maps{A: noMap}, toy.Toy{}, runner.Config{}, root, nil, after)(green).For("a", []string{"add"})

	if !slices.Equal(got.Tests, []string{"test_more"}) {
		t.Errorf("tests %q, want only a's passing test_more", got.Tests)
	}
}

// Without a map of its tree, the selection chooses a function's tests by the
// last green's map (#2128).
func TestPassingSelectionOfWithoutAMapChoosesByTheLastGreens(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	green := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 4}}},
		{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 7}}},
	}}
	after := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{".", "test_add"}: true, {".", "test_sub"}: true}}

	got := passingSelectionOf(&testruntest.Maps{A: noMap}, toy.Toy{}, runner.Config{}, root, nil, after)(green).For(".", []string{"add"})

	if !slices.Equal(got.Tests, []string{"test_add"}) {
		t.Errorf("tests %q, want only test_add, which ran add", got.Tests)
	}
}

// The judged edit deletes the only test file of a package. The file is still
// on disk, but its test is not named for another package (#2128).
func TestPassingSelectionOfDropsATestThatTheEditDeletes(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "e2e/e2e_test.toy": toyE2E})
	add := lang.Unit{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 4}}}
	green := lang.CoverageMap{Packages: map[string]string{".": ".", "e2e": "e2e"}, Units: []lang.Unit{add, {Package: "e2e", Test: "test_e2e"}}}
	port := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{add}}}}
	files := map[string]string{"e2e/e2e_test.toy": runner.Removed}

	got := passingSelectionOf(port, toy.Toy{}, runner.Config{}, root, files, judge.State{Result: lang.Green})(green).For(".", []string{"add"})

	if !slices.Equal(got.Tests, []string{"test_add"}) {
		t.Errorf("tests %q, want only test_add", got.Tests)
	}
}
