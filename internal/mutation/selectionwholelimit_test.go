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

// The whole package's limit is its passing units' map limit, also below the
// test timeout (#1367), as runningUnitsIn's before #1361: a hanging mutant
// does not wait the timeout. With no unit of the package in the map, or an
// untimed one, it is the timeout.
func TestSelectionForWholePackageTakesItsUnitsLimit(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": portedCalc})
	for _, row := range []struct {
		name  string
		units []lang.Unit
		want  time.Duration
	}{
		{"timed", []lang.Unit{{Package: ".", Test: "test_a", Elapsed: time.Second}}, runner.Limit(time.Second)},
		{"none in the map", nil, time.Hour},
		{"untimed", []lang.Unit{{Package: ".", Test: "test_a"}}, time.Hour},
	} {
		t.Run(row.name, func(t *testing.T) {
			cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: row.units}
			s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{TestTimeout: time.Hour}, root, nil, SelectionFacts{Passing: []lang.UnitID{{".", "test_a"}}})

			if got := s.For(".", nil).Limit; got != row.want {
				t.Errorf("limit %s, want %s", got, row.want)
			}
		})
	}
}
