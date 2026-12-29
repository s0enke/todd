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

// A whole package's passing test the map does not know widens its limit to
// the package's by every unit's map times, as For's chosen tests (#1367,
// roborev 891): test_new may take as long as test_ok and test_fail together.
func TestSelectionForWholePackageWidensForAnUnknownPassingTest(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": portedCalc})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_ok", Elapsed: time.Second},
		{Package: ".", Test: "test_fail", Elapsed: 5 * time.Second},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{TestTimeout: time.Hour}, root, nil, SelectionFacts{Passing: []lang.UnitID{{".", "test_ok"}, {".", "test_new"}}})

	if got := s.For(".", nil).Limit; got != runner.Limit(6*time.Second) {
		t.Errorf("limit %s, want the package's %s", got, runner.Limit(6*time.Second))
	}
}
