package main

import (
	"testing"
	"time"
)

// cpuSeconds rounds a CPU limit up to the whole seconds ulimit -t takes
// (#1047), so the budget is never below the limit.
func TestCPUSeconds(t *testing.T) {
	for _, c := range []struct {
		cpu  time.Duration
		want int
	}{
		{time.Second, 1},
		{1200 * time.Millisecond, 2},
		{16 * time.Second, 16},
		{time.Nanosecond, 1},
	} {
		if got := cpuSeconds(c.cpu); got != c.want {
			t.Errorf("cpuSeconds(%v) = %d, want %d", c.cpu, got, c.want)
		}
	}
}
