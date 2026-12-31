package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// A run that timed out says which limit stopped it (#1742): its own, or
// the check's deadline when that comes first.
func TestRunLimitedSaysWhichLimitStoppedIt(t *testing.T) {
	for _, tc := range []struct {
		name       string
		limit      time.Duration
		until      time.Time
		atDeadline bool
	}{
		{"no deadline", time.Minute, time.Time{}, false},
		{"a deadline after its own limit", time.Minute, time.Now().Add(time.Hour), false},
		{"a deadline before its own limit", time.Hour, time.Now().Add(time.Minute), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran, err := Exec{Until: tc.until, After: toytest.FireNow}.RunLimited(t.TempDir(), tc.limit, []string{"sleep", "30"})

			if !ran.TimedOut || ran.AtDeadline != tc.atDeadline || err != nil {
				t.Errorf("timed out %v, at the deadline %v, error %v; want timed out, at the deadline %v", ran.TimedOut, ran.AtDeadline, err, tc.atDeadline)
			}
		})
	}
}
