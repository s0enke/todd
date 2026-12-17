package main

import (
	"testing"
	"time"
)

// run reports the wall time of the CPU baseline's run (#1047), which todd
// logs with the pass 1 stats: a baseline that takes real time reports a
// positive cpuBaselineMs.
func TestRunCPUBaselineMs(t *testing.T) {
	rr := runner{
		baseline:    func(string) string { return "" },
		cpuBaseline: func([]mutant, string) (int64, bool) { time.Sleep(2 * time.Millisecond); return 0, false },
		mutant:      func(mutant, entry, string) string { return "escaped" },
	}

	rep, problem := run([]mutant{{N: 1, ID: "a"}}, []entry{raw(`{"ID":"a"}`)}, "calc", 1, rr)

	if problem != "" || rep.CPUBaselineMs <= 0 {
		t.Errorf("cpuBaselineMs = %d (%q); want a positive wall time", rep.CPUBaselineMs, problem)
	}
}
