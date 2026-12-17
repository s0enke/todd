package main

import "testing"

// The report counts the mutants their CPU limit ended (#1047), so todd logs
// how many spins pass one caught that way; a mutant that ended otherwise is
// not counted.
func TestRunCPULimitedCount(t *testing.T) {
	verdicts := map[string]string{"a": "cpulimit", "b": "killed", "c": "cpulimit"}
	rr := runner{
		baseline: func(string) string { return "" },
		mutant:   func(m mutant, _ entry, _ string) string { return verdicts[m.ID] },
	}

	rep, problem := run([]mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}, {N: 3, ID: "c"}}, []entry{raw(`{"ID":"a"}`), raw(`{"ID":"b"}`), raw(`{"ID":"c"}`)}, "calc", 2, rr)

	if problem != "" || rep.CPULimited != 2 {
		t.Errorf("CPULimited = %d (%q), want 2", rep.CPULimited, problem)
	}
}
