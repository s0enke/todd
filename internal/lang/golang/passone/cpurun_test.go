package main

import (
	"testing"
	"time"
)

// cpuRun hands the mutant's CPU limit to the run (#1047): a mutant planned
// with 16 s of CPU runs under 16 s, beside its wall limit.
func TestCPURun(t *testing.T) {
	var got time.Duration
	run := cpuRun(mutant{CPULimitMs: 16000}, func(_ string, _, cpu time.Duration, _ []string, _ string, _ ...string) outcome {
		got = cpu
		return outcome{}
	})

	run("dir", time.Second, nil, "bin")

	if want := 16 * time.Second; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
