package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// limitsAsked is toy whose coverage run keeps the units it is asked for.
type limitsAsked struct {
	toy.Toy
	asked *[]lang.Unit
}

func (k limitsAsked) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	*k.asked = only
	return &lang.Analysis{Argv: []string{"true"}}
}

// A coverage run gives each unit the map has timed its own limit by Q84's
// rule (#1458), never longer than the test timeout. One without a time gets
// none: it keeps the test timeout.
func TestCoverageUnitsLimitsEachTimedUnit(t *testing.T) {
	t.Parallel()
	var asked []lang.Unit
	c := LoadConfig()
	c.TestTimeout = time.Minute

	_, _, _, _, _ = CoverageUnits(limitsAsked{asked: &asked}, c, []lang.Unit{
		{Package: "p", Test: "test_timed", Elapsed: time.Second},
		{Package: "p", Test: "test_slow", Elapsed: 40 * time.Second},
		{Package: "p", Test: "test_new"},
	}, t.TempDir())

	want := []time.Duration{12 * time.Second, time.Minute, 0}
	if len(asked) != len(want) {
		t.Fatalf("asked for %d units, want %d", len(asked), len(want))
	}
	for i, u := range asked {
		if u.Limit != want[i] {
			t.Errorf("%s: limit %v, want %v", u.Test, u.Limit, want[i])
		}
	}
}
