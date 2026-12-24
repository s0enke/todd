package main

import (
	"sync"
	"testing"
)

// A plan entry runs under todd's CPU limit (#1439), and its wall limit widens
// 4× once with it, as load stretches the wall time but not the CPU time
// (#1047). An entry without one keeps its planned wall limit.
func TestRunKeepsAPlannedCPULimit(t *testing.T) {
	var mu sync.Mutex
	got := map[string]mutant{}
	rr := runner{
		baseline: func(string) string { return "" },
		mutant: func(m mutant, _ entry, _ string) string {
			mu.Lock()
			defer mu.Unlock()
			got[m.ID] = m
			return "escaped"
		},
	}

	run([]mutant{{N: 1, ID: "a", LimitMs: 12000, CPULimitMs: 30000}, {N: 2, ID: "b", LimitMs: 5000}}, []entry{raw(`{"ID":"a"}`), raw(`{"ID":"b"}`)}, "calc", 2, rr)

	for id, want := range map[string][2]int64{"a": {30000, 48000}, "b": {0, 5000}} {
		if m := got[id]; m.CPULimitMs != want[0] || m.LimitMs != want[1] {
			t.Errorf("mutant %s ran with CPU %d ms, wall %d ms; want CPU %d ms, wall %d ms", id, m.CPULimitMs, m.LimitMs, want[0], want[1])
		}
	}
}
