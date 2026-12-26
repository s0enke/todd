package runner

import (
	"testing"
	"time"
)

// A run cancelled while its command runs returns ErrCancelled itself, with
// no command line in front (#1806): the cancel is no fault of the command.
func TestRunCancelledWhileItRunsReturnsTheBareError(t *testing.T) {
	done := make(chan struct{})
	e := Exec{Done: done, After: func(time.Duration) <-chan time.Time { // asked for once the command runs
		close(done)
		return nil
	}}

	out, exit, timedOut, err := e.RunWithin(t.TempDir(), time.Minute, []string{"sleep", "60"})

	if out != nil || exit != 0 || timedOut || err != ErrCancelled {
		t.Errorf("got %q, exit %d, timed out %v, error %v; want ErrCancelled only", out, exit, timedOut, err)
	}
}
