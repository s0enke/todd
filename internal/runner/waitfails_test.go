package runner

import (
	"errors"
	"os/exec"
	"testing"
	"time"
)

// A command that todd cannot wait for returns an error and exit 0 (#1830):
// here it exits 0 while its child still holds its stdout, past the pipe
// grace. The child dies with the run's group.
func TestRunWithinWaitFails(t *testing.T) {
	t.Parallel()
	e := Exec{PipeGrace: 100 * time.Millisecond} // a short wait (#1714)

	out, exit, timedOut, err := e.RunWithin(t.TempDir(), time.Minute, []string{"sh", "-c", "sleep 60 &"})

	if !errors.Is(err, exec.ErrWaitDelay) || exit != 0 || timedOut || out != nil {
		t.Errorf("got %q, exit %d, timed out %v, error %v; want exec.ErrWaitDelay, exit 0", out, exit, timedOut, err)
	}
}
