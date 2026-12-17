package main

import (
	"testing"
	"time"
)

// runBinCPU runs the binary under a CPU limit as well as the wall limit
// (#1047): a spin ends at its CPU budget, long before the wall limit, and
// reads as cpuLimited; a sleep burns no CPU, so only the wall limit ends it,
// as timedOut; a run inside both limits reads as runBin's. A binary that
// spins in the kernel (dd) counts its sys time against the budget too. A
// signal below the budget, or without a CPU limit, is no CPU-limit ending.
func TestRunBinCPU(t *testing.T) {
	for _, c := range []struct {
		name      string
		argv      []string
		wall, cpu time.Duration
		want      func(outcome) bool
	}{
		{"spin", []string{"sh", "-c", "while :; do :; done"}, time.Minute, time.Second, func(o outcome) bool { return o.cpuLimited && o.signaled && !o.timedOut }},
		{"sys spin", []string{"dd", "if=/dev/zero", "of=/dev/null", "bs=1048576"}, time.Minute, 2 * time.Second, func(o outcome) bool { return o.cpuLimited && o.signaled }},
		{"sleep", []string{"sh", "-c", "sleep 5"}, 200 * time.Millisecond, time.Second, func(o outcome) bool { return o.timedOut && !o.cpuLimited }},
		{"exit", []string{"sh", "-c", "exit 3"}, time.Minute, time.Second, func(o outcome) bool { return o == outcome{exited: true, code: 3} }},
		{"killed below budget", []string{"sh", "-c", "kill -KILL $$"}, time.Minute, 3 * time.Second, func(o outcome) bool { return o.signaled && !o.cpuLimited }},
		{"killed without a CPU limit", []string{"sh", "-c", "kill -KILL $$"}, time.Minute, 0, func(o outcome) bool { return o.signaled && !o.cpuLimited }},
	} {
		start := time.Now()
		got := runBinCPU(t.TempDir(), c.wall, c.cpu, nil, c.argv[0], c.argv[1:]...)
		if !c.want(got) || time.Since(start) > 30*time.Second {
			t.Errorf("%s: runBinCPU = %+v after %v", c.name, got, time.Since(start))
		}
	}
}
