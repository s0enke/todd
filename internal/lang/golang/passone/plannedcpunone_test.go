package main

import "testing"

// The baseline measures only for an entry left without a CPU limit after
// the type check (#1439): here the type check removes the one entry without
// todd's CPU limit, so no measuring run builds or runs the package.
func TestRunMeasuresNoBaselineWhenEveryKeptEntryHasACPULimit(t *testing.T) {
	calls := 0
	rr := runner{
		baseline:    func(string) string { return "" },
		cpuBaseline: func([]mutant, string) (int64, bool) { calls++; return 3000, true },
		typeCheck:   func([]mutant, string) (map[int]bool, string) { return map[int]bool{2: true}, "" },
		mutant:      func(mutant, entry, string) string { return "escaped" },
	}

	rep, _ := run([]mutant{{N: 1, ID: "a", LimitMs: 12000, CPULimitMs: 30000}, {N: 2, ID: "b", LimitMs: 5000}}, []entry{raw(`{"ID":"a"}`), raw(`{"ID":"b"}`)}, "calc", 1, rr)

	if calls != 0 || rep.CPUBaselines != 0 {
		t.Errorf("%d baseline calls, cpuBaselines %d; want none", calls, rep.CPUBaselines)
	}
}

// Any kept entry without a CPU limit needs the baseline, wherever it stands
// in the plan: here the first, before one that carries todd's (#1439).
func TestRunMeasuresTheBaselineForAnyEntryWithoutACPULimit(t *testing.T) {
	calls := 0
	rr := runner{
		baseline:    func(string) string { return "" },
		cpuBaseline: func([]mutant, string) (int64, bool) { calls++; return 3000, true },
		mutant:      func(mutant, entry, string) string { return "escaped" },
	}

	rep, _ := run([]mutant{{N: 1, ID: "a", LimitMs: 5000}, {N: 2, ID: "b", LimitMs: 12000, CPULimitMs: 30000}}, []entry{raw(`{"ID":"a"}`), raw(`{"ID":"b"}`)}, "calc", 1, rr)

	if calls != 1 || rep.CPUBaselines != 1 {
		t.Errorf("%d baseline calls, cpuBaselines %d; want one", calls, rep.CPUBaselines)
	}
}
