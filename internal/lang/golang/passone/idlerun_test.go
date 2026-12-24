package main

import (
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// runBinIdle asks the CPU reading of the run's own process once, at the cut
// point (#1918). An idle run ends there, long before its wall limit, marked as
// the idle cut's. One that used CPU time, or that has no reading, goes on to
// its wall limit, and one that is not armed is not asked.
func TestRunBinIdle(t *testing.T) {
	sleep, spin := []string{"-c", "sleep 60"}, []string{"-c", "while :; do :; done"}
	for _, c := range []struct {
		name         string
		args         []string
		wall, idleAt time.Duration
		used         time.Duration // the reading
		ok           bool
		wantCut      bool
		wantAsked    int32
	}{
		{"a sleep is cut", sleep, time.Minute, 100 * time.Millisecond, 0, true, true, 1},
		{"a spin is kept", spin, 500 * time.Millisecond, 100 * time.Millisecond, time.Second, true, false, 1},
		{"no reading: kept", sleep, 500 * time.Millisecond, 100 * time.Millisecond, 0, false, false, 1},
		{"not armed", sleep, 500 * time.Millisecond, 0, 0, true, false, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			var asked atomic.Int32
			reading := func(pid int) (time.Duration, bool) {
				asked.Add(1)
				if pgid, err := syscall.Getpgid(pid); err != nil || pgid != pid {
					t.Errorf("asked for process %d of group %d (%v), want the run's own", pid, pgid, err)
				}
				return c.used, c.ok
			}

			start := time.Now()
			o, _ := runBinIdle(t.TempDir(), c.wall, c.idleAt, 30*time.Second, reading, nil, "sh", c.args...)

			if o.idleCut != c.wantCut || o.timedOut == c.wantCut || !o.signaled || o.cpuLimited || verdict(o) != "timedout" {
				t.Errorf("outcome %+v, want idleCut %v, else timedOut", o, c.wantCut)
			}
			if wall := time.Since(start); wall > 30*time.Second {
				t.Errorf("ended after %v", wall)
			}
			if got := asked.Load(); got != c.wantAsked {
				t.Errorf("asked %d times, want %d", got, c.wantAsked)
			}
		})
	}
}
