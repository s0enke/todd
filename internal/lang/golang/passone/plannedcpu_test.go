package main

import (
	"sync"
	"testing"
)

// A plan entry that carries todd's CPU limit (#1439), from its tests' CPU
// times in the map, runs under it; only an entry without one takes the
// measured baseline's. Each widens its wall limit 4× once, with its CPU
// limit.
func TestRunKeepsAPlannedCPULimit(t *testing.T) {
	var mu sync.Mutex
	got := map[string]mutant{}
	calls := 0
	rr := runner{
		baseline:    func(string) string { return "" },
		cpuBaseline: func([]mutant, string) (int64, bool) { calls++; return 3000, true },
		mutant: func(m mutant, _ entry, _ string) string {
			mu.Lock()
			defer mu.Unlock()
			got[m.ID] = m
			return "escaped"
		},
	}

	run([]mutant{{N: 1, ID: "a", LimitMs: 12000, CPULimitMs: 30000}, {N: 2, ID: "b", LimitMs: 5000}}, []entry{raw(`{"ID":"a"}`), raw(`{"ID":"b"}`)}, "calc", 2, rr)

	if calls != 1 {
		t.Errorf("%d baseline calls, want 1 for the entry without a CPU limit", calls)
	}
	for id, want := range map[string][2]int64{"a": {30000, 48000}, "b": {16000, 20000}} {
		if m := got[id]; m.CPULimitMs != want[0] || m.LimitMs != want[1] {
			t.Errorf("mutant %s ran with CPU %d ms, wall %d ms; want CPU %d ms, wall %d ms", id, m.CPULimitMs, m.LimitMs, want[0], want[1])
		}
	}
}
