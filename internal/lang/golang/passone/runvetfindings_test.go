package main

import (
	"reflect"
	"testing"
)

// run copies the runner's vet findings by analyzer into the report (#1276),
// so todd logs which analyzers drove the vet fallbacks.
func TestRunVetFindings(t *testing.T) {
	rr := runner{
		baseline: func(string) string { return "" },
		oneBuildOutput: func([]mutant, string) (map[int]fallbackKind, string) {
			return map[int]fallbackKind{}, ""
		},
		vetFindings: func() map[string]int { return map[string]int{"composites": 3} },
		switched:    func(mutant, string) string { return "killed" },
		mutant:      func(mutant, entry, string) string { return "escaped" },
	}

	rep, problem := run([]mutant{{N: 1, ID: "a"}}, []entry{raw(`{"ID":"a"}`)}, "calc", 1, rr)

	if want := map[string]int{"composites": 3}; problem != "" || !reflect.DeepEqual(rep.VetFindings, want) {
		t.Errorf("got %v (%q), want %v", rep.VetFindings, problem, want)
	}
}
