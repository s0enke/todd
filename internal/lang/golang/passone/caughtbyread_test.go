package main

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/lang/golang"
)

// The adapter reads the names from the report as the helper writes it (#2134):
// each side has a struct of its own for the field, and this test joins them.
func TestTheAdapterReadsTheHelpersNames(t *testing.T) {
	names := map[string]string{"a": "TestA"}
	rep, problem := run([]mutant{{N: 1, ID: "a"}}, []entry{raw(`{"ID":"a"}`)}, "calc", 1, runner{
		mutant:   func(mutant, entry, string) string { return "killed" },
		caughtBy: func() map[string]string { return names },
	})
	if problem != "" {
		t.Fatal(problem)
	}
	b, err := json.Marshal(rep)
	if err != nil {
		t.Fatal(err)
	}

	if got := (golang.Go{}).CaughtBy(b); !maps.Equal(got, names) {
		t.Errorf("the adapter reads %v from %s, want %v", got, b, names)
	}
}
