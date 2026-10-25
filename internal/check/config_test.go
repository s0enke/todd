package check

import (
	"testing"
	"time"
)

// ConfigFrom reads the config from KEY=VALUE pairs instead of the process
// env (#174): in-process checks in parallel each get their own.
func TestConfigFrom(t *testing.T) {
	c := ConfigFrom([]string{"TODD_TEST_TIMEOUT=7s", "TODD_MUTATION_TIMEOUT=3s", "TODD_EXEC=env X=1"})
	if c.testTimeout != "7s" || c.mutationTimeout != "3s" || c.execPrefix != "env X=1" {
		t.Errorf("got %+v", c)
	}
	if d := ConfigFrom(nil); d.testTimeout != "5m" || d.mutationTimeout != "4m" || d.execPrefix != "" {
		t.Errorf("defaults: got %+v", d)
	}
}

// Other pairs go to every tool run, e.g. a marker file a fixture's test
// writes.
func TestConfigFromPassesOtherEnvToTools(t *testing.T) {
	c := ConfigFrom([]string{"MARK=hello"})

	out, _, _, err := runWithin(c, t.TempDir(), 10*time.Second, []string{"sh", "-c", "echo $MARK"})

	if err != nil || string(out) != "hello\n" {
		t.Errorf("got %q, %v, want \"hello\\n\"", out, err)
	}
}
