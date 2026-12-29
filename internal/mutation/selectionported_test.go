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

// The behaviours the old selections' tests pinned that no Selection test
// pinned yet (#1330 contract), ported before those tests go.

const portedCalc = "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"

// plainOnly is toy without TestsMutation: it cannot run only some tests.
type plainOnly struct{ lang.Language }

// A language that cannot run only some tests stays itself (#497), as
// TestTestsRunningInLeavesUnselectingAlone pinned.
func TestSelectionMutatorLeavesAPlainLanguageAlone(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": portedCalc})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
	}}
	l := plainOnly{toy.Toy{}}

	if got := BoundSelection(testruntest.MapOf(cov), l, runner.Config{}, root, nil, SelectionFacts{}).run(".", []string{"add"}); got != lang.Language(l) {
		t.Errorf("got %#v, want the language itself", got)
	}
}

// A unit is known by its package and name (#1319), as
// TestRunningFuncUnitsKnowsAUnitByItsPackage pinned: other's test_new does
// not make "."'s test_new known, so it runs as one the map does not know.
func TestSelectionForKnowsAUnitByItsPackage(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": portedCalc})
	cov := lang.CoverageMap{Packages: map[string]string{".": ".", "other": "other"}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: "other", Test: "test_new", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{Passing: []lang.UnitID{{".", "test_add"}, {".", "test_new"}}})

	if got := s.For(".", []string{"add"}); !slices.Equal(got.Tests, []string{"test_add", "test_new"}) {
		t.Errorf("choice %+v, want test_add and the unknown test_new", got)
	}
}

// A test is known by its data sets (#1320), as
// TestRunningFuncUnitsKnowsATestByItsSubtests pinned: test_sub, whose data
// set ran only sub, is not one the map does not know, and test_subtle is not
// a data set of test_sub.
func TestSelectionForKnowsATestByItsDataSets(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": portedCalc})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: ".", Test: "test_sub/x", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
		{Package: ".", Test: "test_subtle", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{Passing: []lang.UnitID{{".", "test_add"}, {".", "test_sub"}}})

	if got := s.For(".", []string{"add"}); !slices.Equal(got.Tests, []string{"test_add"}) {
		t.Errorf("choice %+v, want only test_add", got)
	}
}

// The whole package runs its own passing units and those of a package the
// map does not know, in every dir (#1207), as
// TestRunningUnitsRunsEachDirsOwnTests pinned.
func TestSelectionForWholePackageRunsEachDirsOwnPassingUnits(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": portedCalc})
	cov := lang.CoverageMap{Packages: map[string]string{".": ".", "sub": "sub"}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{Passing: []lang.UnitID{{".", "test_a"}, {"sub", "test_b"}, {"new", "test_c"}}})

	for _, tc := range []struct {
		pkg  string
		want []string
	}{{".", []string{"test_a", "test_c"}}, {"sub", []string{"test_b", "test_c"}}} {
		if got := s.For(tc.pkg, nil); !slices.Equal(got.Tests, tc.want) {
			t.Errorf("%s: choice %+v, want %v", tc.pkg, got, tc.want)
		}
	}
}

// The whole package's limit times a passing test by its data sets (#1320),
// as TestRunningUnitsTimesATestByItsSubtests pinned: test_a's 3 s, not
// test_ab's minute.
func TestSelectionForWholePackageTimesATestByItsDataSets(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": portedCalc})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_a/x", Elapsed: time.Second},
		{Package: ".", Test: "test_a/y", Elapsed: 2 * time.Second},
		{Package: ".", Test: "test_ab", Elapsed: time.Minute},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{TestTimeout: time.Second}, root, nil, SelectionFacts{Passing: []lang.UnitID{{".", "test_a"}}})

	if got := s.For(".", nil); got.Limit != runner.Limit(3*time.Second) {
		t.Errorf("choice %+v, want the limit of test_a's 3 s", got)
	}
}
