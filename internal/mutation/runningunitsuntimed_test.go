package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// untimedSeen is toy, keeping the limit its mutation run gets.
type untimedSeen struct {
	toy.Toy
	limit *time.Duration
}

func (l untimedSeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*l.limit = limit
	return l.Toy.TestsMutation(dir, funcs, tests, limit)
}

// A dir that runs a test the map has no time for keeps the given limit
// (#1287): a new test, or a unit the map ran untimed, may take longer than
// the timed ones' limit.
func TestRunningUnitsKeepsTheLimitForAnUntimedTest(t *testing.T) {
	for _, c := range []struct {
		name  string
		units []lang.Unit
	}{
		{"not in the map", []lang.Unit{{Package: ".", Test: "test_a", Elapsed: time.Second}}},
		{"untimed", []lang.Unit{{Package: ".", Test: "test_a", Elapsed: time.Second}, {Package: ".", Test: "test_b"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: c.units}
			var limit time.Duration
			l := RunningFuncUnits(untimedSeen{limit: &limit}, "", []lang.UnitID{{".", "test_a"}, {".", "test_b"}}, cov, 15*time.Minute)

			l.Mutation(".", nil)

			if limit != 15*time.Minute {
				t.Errorf("limit %v, want the given 15m", limit)
			}
		})
	}
}
