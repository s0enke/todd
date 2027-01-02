package runner

import (
	"testing"
	"time"
)

// A command never gets TODD_METRICS of the caller (#1888): a todd that runs
// in the tests of a project would write its lines to the log of the check
// that runs those tests.
func TestRunWithinKeepsTheMetricsFileFromTheCommand(t *testing.T) {
	t.Setenv("TODD_METRICS", "/tmp/m.jsonl")

	out, _, _, err := Exec{}.RunWithin(t.TempDir(), 10*time.Second, []string{"sh", "-c", `echo "${TODD_METRICS-none}"`})

	if err != nil || string(out) != "none\n" {
		t.Errorf("TODD_METRICS of the command: %q (%v), want none", out, err)
	}
}
