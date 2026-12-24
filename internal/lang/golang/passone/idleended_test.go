package main

import (
	"sync/atomic"
	"testing"
	"time"
)

// A run that ended before its cut point is not asked for the idle cut (#1918):
// its process id may be another process's by then.
func TestRunBinIdleEndedBeforeTheCutPoint(t *testing.T) {
	var asked atomic.Bool
	reading := func(int) (time.Duration, bool) {
		asked.Store(true)
		return 0, true
	}

	o, _ := runBinIdle(t.TempDir(), time.Minute, 2*time.Second, 30*time.Second, reading, nil, "sh", "-c", "exit 3")
	time.Sleep(2500 * time.Millisecond)

	if want := (outcome{exited: true, code: 3}); o != want || asked.Load() {
		t.Errorf("outcome %+v, asked %v; want %+v, not asked", o, asked.Load(), want)
	}
}
