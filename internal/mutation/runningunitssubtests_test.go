package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// subtestsSeen is toy, keeping the limit its mutation run gets.
type subtestsSeen struct {
	toy.Toy
	limit *time.Duration
}

func (l subtestsSeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*l.limit = limit
	return l.Toy.TestsMutation(dir, funcs, tests, limit)
}

// A test the map knows only by its subtests' units is timed by them
// (#1320): a parent test with data sets does not widen its dir's mutant to
// the whole test timeout.
func TestRunningUnitsTimesATestByItsSubtests(t *testing.T) {
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_a/x", Elapsed: time.Second},
		{Package: ".", Test: "test_a/y", Elapsed: 2 * time.Second},
		{Package: ".", Test: "test_ab", Elapsed: time.Minute},
	}}
	var limit time.Duration
	l := RunningFuncUnits(subtestsSeen{limit: &limit}, "", []lang.UnitID{{".", "test_a"}}, cov, 15*time.Minute)

	l.Mutation(".", nil)

	if limit != 16*time.Second {
		t.Errorf("limit %v, want 16s: twice the 3 s of test_a's subtests plus 10 s", limit)
	}
}
