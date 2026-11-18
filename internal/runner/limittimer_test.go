package runner

import (
	"testing"
	"time"
)

// RunWithin's limit runs on its After when set (#817), so a test can fire
// the limit's SIGTERM on an event, not on the wall clock. Here it fires at
// once: the run times out, and After got the limit.
func TestRunWithinTimesOutWhenItsTimerFires(t *testing.T) {
	var got []time.Duration
	e := Exec{After: func(d time.Duration) <-chan time.Time {
		got = append(got, d)
		ch := make(chan time.Time)
		close(ch)
		return ch
	}}

	_, _, timedOut, err := e.RunWithin(t.TempDir(), time.Second, []string{"sleep", "30"})

	if !timedOut || err != nil || len(got) != 1 || got[0] != time.Second {
		t.Errorf("timed out %v, error %v, After got %v; want timed out, After once with 1s", timedOut, err, got)
	}
}

// Without After the limit runs on the real clock: past it the run is
// killed, long before its command would end.
func TestRunWithinTimesOutOnTheRealClockByDefault(t *testing.T) {
	start := time.Now()

	_, _, timedOut, err := Exec{}.RunWithin(t.TempDir(), 100*time.Millisecond, []string{"sleep", "30"})

	if took := time.Since(start); !timedOut || err != nil || took > 20*time.Second {
		t.Errorf("timed out %v, error %v after %v; want timed out well before the 30s sleep ends", timedOut, err, took)
	}
}
