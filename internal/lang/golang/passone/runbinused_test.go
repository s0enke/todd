package main

import (
	"testing"
	"time"
)

// runBinUsed is runBinCPU with the run's CPU time (#1499): a spin in user
// code (sh) or in the kernel (dd) used about its budget, a sleep that the
// wall limit ends almost none, and a binary that never starts none.
func TestRunBinUsed(t *testing.T) {
	for _, c := range []struct {
		name     string
		argv     []string
		wall     time.Duration
		cpu      time.Duration
		want     string // the verdict
		min, max time.Duration
	}{
		{"spin", []string{"sh", "-c", "while :; do :; done"}, time.Minute, 2 * time.Second, "cpulimit", time.Second, time.Minute},
		{"sys spin", []string{"dd", "if=/dev/zero", "of=/dev/null", "bs=1048576"}, time.Minute, 2 * time.Second, "cpulimit", time.Second, time.Minute},
		{"sleep", []string{"sleep", "5"}, 200 * time.Millisecond, 0, "timedout", 0, 200 * time.Millisecond},
		{"never starts", []string{"/no/such/binary"}, time.Minute, 0, "errored", 0, 0},
	} {
		o, used := runBinUsed(t.TempDir(), c.wall, c.cpu, nil, c.argv[0], c.argv[1:]...)
		if v := verdict(o); v != c.want || used < c.min || used > c.max {
			t.Errorf("%s: %s with %v of CPU time, want %s with %v to %v", c.name, v, used, c.want, c.min, c.max)
		}
	}
}
