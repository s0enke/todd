package main

import (
	"sync"
	"testing"
)

// run measures the package's CPU baseline once before the queue (#1047):
// each mutant then runs under a CPU limit by Q84's rule on that CPU time
// (2 × 3 s + 10 s = 16 s) and a wall limit four times its planned one, as
// load stretches the wall time but not the CPU time.
func TestRunCPUBaseline(t *testing.T) {
	var mu sync.Mutex
	got := map[string]mutant{}
	calls := 0
	rr := runner{
		baseline: func(string) string { return "" },
		cpuBaseline: func(plan []mutant, pkg string) (int64, bool) {
			calls++
			return 3000, true
		},
		mutant: func(m mutant, _ entry, _ string) string {
			mu.Lock()
			defer mu.Unlock()
			got[m.ID] = m
			return "escaped"
		},
	}

	rep, problem := run([]mutant{{N: 1, ID: "a", LimitMs: 12000}, {N: 2, ID: "b", LimitMs: 5000}}, []entry{raw(`{"ID":"a"}`), raw(`{"ID":"b"}`)}, "calc", 2, rr)

	if problem != "" || calls != 1 || rep.CPUBaselines != 1 {
		t.Fatalf("problem %q, %d baseline calls, cpuBaselines %d; want one baseline", problem, calls, rep.CPUBaselines)
	}
	for id, want := range map[string][2]int64{"a": {16000, 48000}, "b": {16000, 20000}} {
		if m := got[id]; m.CPULimitMs != want[0] || m.LimitMs != want[1] {
			t.Errorf("mutant %s ran with CPU %d ms, wall %d ms; want CPU %d ms, wall %d ms", id, m.CPULimitMs, m.LimitMs, want[0], want[1])
		}
	}
}

// A baseline that could not measure (its run failed or timed out) leaves
// every mutant on its planned wall limit and without a CPU limit (#1047).
func TestRunCPUBaselineFailed(t *testing.T) {
	var got mutant
	rr := runner{
		baseline:    func(string) string { return "" },
		cpuBaseline: func([]mutant, string) (int64, bool) { return 3000, false },
		mutant:      func(m mutant, _ entry, _ string) string { got = m; return "escaped" },
	}

	run([]mutant{{N: 1, ID: "a", LimitMs: 12000}}, []entry{raw(`{"ID":"a"}`)}, "calc", 1, rr)

	if got.CPULimitMs != 0 || got.LimitMs != 12000 {
		t.Errorf("ran with CPU %d ms, wall %d ms; want no CPU limit, wall 12000 ms", got.CPULimitMs, got.LimitMs)
	}
}
