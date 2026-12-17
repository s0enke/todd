package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A unit's run records its CPU time beside its wall time (#1439), from the
// test binary's process state: a selection's CPU limit derives from it. A
// binary that sleeps burns almost none; one that spins burns about its wall
// time. One that spends it in syscalls counts its system time too.
func TestRanRecordsTheUnitsCPUTime(t *testing.T) {
	for name, c := range map[string]struct {
		script         string
		atLeast, below time.Duration
	}{
		"sleeps":   {"sleep 1", 0, 500 * time.Millisecond},
		"spins":    {`end=$(( $(date +%s) + 2 )); while [ "$(date +%s)" -lt "$end" ]; do :; done`, 300 * time.Millisecond, time.Hour},
		"syscalls": {"dd if=/dev/zero of=/dev/null bs=1 count=1000000 2>/dev/null", 200 * time.Millisecond, time.Hour},
	} {
		t.Run(name, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "a.test")
			if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+c.script+"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			u := &unit{Package: "example.com/calc", Test: "TestA", dir: t.TempDir(), binary: bin}

			_ = ran(u, filepath.Join(t.TempDir(), "cov"), "1m", nil) // no counters: reading them fails after the run

			if u.CPU < c.atLeast || u.CPU >= c.below {
				t.Errorf("cpu %v, want at least %v and below %v (wall %v)", u.CPU, c.atLeast, c.below, u.Elapsed)
			}
		})
	}
}
