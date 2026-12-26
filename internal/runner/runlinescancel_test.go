package runner

import (
	"slices"
	"testing"
	"time"
)

// A run cancelled after its first line returns ErrCancelled, never a clean
// exit 0, and has handed over that line (#1806).
func TestRunLinesCancelledIsAnError(t *testing.T) {
	done := make(chan struct{})
	var got []string

	ran, err := Exec{Done: done}.RunLines(t.TempDir(), time.Minute, []string{"sh", "-c", "echo a; sleep 60"}, func(line []byte) {
		got = append(got, string(line))
		close(done)
	})

	if !slices.Equal(got, []string{"a"}) || ran.TimedOut || err != ErrCancelled {
		t.Errorf("lines %q, timed out %v, error %v; want a, ErrCancelled", got, ran.TimedOut, err)
	}
}
