package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// limitSeen is toy, keeping the limit its mutation run gets.
type limitSeen struct {
	toy.Toy
	limit *time.Duration
}

func (l limitSeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*l.limit = limit
	return l.Toy.TestsMutation(dir, funcs, tests, limit)
}

// A dir's mutant stops at the limit of the units it runs, by their times in
// the map (#1287), as pass two's: a looping mutant of a package whose tests
// take a second does not run for the whole test timeout. sub's slow unit
// runs in sub only.
func TestRunningUnitsStopsAtItsUnitsLimit(t *testing.T) {
	cov := lang.CoverageMap{Packages: map[string]string{".": ".", "sub": "sub"}, Units: []lang.Unit{
		{Package: ".", Test: "test_a", Elapsed: time.Second},
		{Package: ".", Test: "test_b", Elapsed: 2 * time.Second},
		{Package: "sub", Test: "test_c", Elapsed: 100 * time.Second},
	}}
	var limit time.Duration
	l := RunningFuncUnits(limitSeen{limit: &limit}, "", []lang.UnitID{{".", "test_a"}, {".", "test_b"}, {"sub", "test_c"}}, cov, 15*time.Minute)

	l.Mutation(".", nil)

	if limit != 16*time.Second {
		t.Errorf("limit %v, want 16s: twice the 3 s of test_a and test_b plus 10 s", limit)
	}
}
