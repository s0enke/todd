package main

import "testing"

// The vet views of a one build that compiled (#1276) are logged on the pass 1
// stats line: run copies how many views the runner vetted and the vet's wall
// time into the report.
func TestRunVetStats(t *testing.T) {
	rr := runner{
		baseline: func(string) string { return "" },
		oneBuildOutput: func([]mutant, string) (map[int]fallbackKind, string) {
			return map[int]fallbackKind{}, ""
		},
		vetStats: func() (int, int64) { return 2, 30 },
		switched: func(mutant, string) string { return "killed" },
		mutant:   func(mutant, entry, string) string { return "escaped" },
	}

	rep, problem := run([]mutant{{N: 1, ID: "a"}}, []entry{raw(`{"ID":"a"}`)}, "calc", 1, rr)

	if problem != "" || rep.VetViews != 2 || rep.VetMs != 30 {
		t.Errorf("got %d views, %d ms (%q); want 2 views, 30 ms", rep.VetViews, rep.VetMs, problem)
	}
}
