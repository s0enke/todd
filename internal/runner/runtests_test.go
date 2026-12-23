package runner

import (
	"testing"
	"time"
)

// RunTests stops the command 10 s after timeout, as Run does, and says that
// it timed out (#1829).
func TestRunTestsLimitsAfterTheWatchdogGrace(t *testing.T) {
	var limit time.Duration
	e := Exec{After: func(d time.Duration) <-chan time.Time {
		limit = d
		return time.After(0)
	}}

	ran, err := e.RunTests(t.TempDir(), time.Minute, []string{"sleep", "30"})

	if limit != 70*time.Second || !ran.TimedOut || ran.AtDeadline || err != nil {
		t.Errorf("limit %v, timed out %v, at the deadline %v, error %v; want 1m10s, timed out at its own limit", limit, ran.TimedOut, ran.AtDeadline, err)
	}
}
