package plain

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
)

// A coverage run that ends in time has no problem, also if the check's
// deadline comes before its own limit (#2044).
func TestPlainMapsOfARunThatEndsBeforeTheDeadline(t *testing.T) {
	t.Parallel()
	c := runner.LoadConfig()
	c.TestTimeout, c.Until = 10*time.Minute, time.Now().Add(5*time.Minute)

	a := runner.PlainMaps{L: coverageBy{argv: []string{"echo", "pass test_add"}}, C: c, Dir: t.TempDir()}.Units("", nil, nil)

	if a.Problem != "" || a.TimedOut || len(a.Ran) != 1 {
		t.Errorf("got %+v, want one unit and no problem", a)
	}
}

// A coverage run that the check's deadline stopped before its own limit
// timed out, but that is no fact about the tree: it has no cause (#2044).
func TestPlainMapsCauseOfARunStoppedAtTheDeadline(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		until time.Time
		cause string
	}{
		{"a deadline after its own limit", time.Now().Add(time.Hour), "timeout"},
		{"a deadline before its own limit", time.Now().Add(time.Minute), ""},
	} {
		c := runner.LoadConfig()
		c.TestTimeout, c.Until, c.After = 10*time.Minute, tc.until, toytest.FireNow

		a := runner.PlainMaps{L: coverageBy{argv: []string{"sleep", "60"}}, C: c, Dir: t.TempDir()}.Units("", nil, nil)

		if a.Cause != tc.cause || !a.TimedOut || a.Problem == "" {
			t.Errorf("%s: got %+v, want timed out with a problem and cause %q", tc.name, a, tc.cause)
		}
	}
}
