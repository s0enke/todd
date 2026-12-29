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

// A chosen test the map has no time for takes the package's limit by its
// timed units' map times, not the test timeout (#1367): test_new is cut
// short only if it is slower than its package's tests together (#1066).
func TestSelectionForTimesAnUntimedTestByItsPackage(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": portedCalc})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: ".", Test: "test_sub", Elapsed: 2 * time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{TestTimeout: time.Hour}, root, nil, SelectionFacts{Passing: []lang.UnitID{{".", "test_add"}, {".", "test_new"}}})

	got := s.For(".", []string{"add"})
	if !slices.Equal(got.Tests, []string{"test_add", "test_new"}) || got.Limit != runner.Limit(3*time.Second) {
		t.Errorf("choice %+v, want test_add and test_new at the limit of the package's 3 s", got)
	}
}
