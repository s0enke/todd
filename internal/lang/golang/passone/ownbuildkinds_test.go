package main

import (
	"reflect"
	"testing"
)

// Each mutant that falls back to its own build is reported with its listing
// entry and the kind of its fallback (#1165), so todd logs why a package's
// own builds cost what they do: run takes the kinds from oneBuildKinds, and a
// mutant it names none for ran against the one build.
func TestRunOwnBuildKinds(t *testing.T) {
	plan := []mutant{{N: 1, ID: "sw"}, {N: 2, ID: "expr"}, {N: 3, ID: "none"}}
	listing := []entry{raw(`{"ID":"sw"}`), raw(`{"ID":"expr"}`), raw(`{"ID":"none"}`)}
	rr := runner{
		baseline: func(string) string { return "" },
		oneBuildKinds: func([]mutant, string) (map[int]fallbackKind, bool) {
			return map[int]fallbackKind{2: "non-boolean expression", 3: "no overlay replace"}, false
		},
		switched: func(mutant, string) string { return "killed" },
		mutant:   func(mutant, entry, string) string { return "escaped" },
	}

	rep, problem := run(plan, listing, "calc", 2, rr)

	want := report{
		Killed:    []entry{raw(`{"ID":"sw"}`)},
		Escaped:   []entry{raw(`{"ID":"expr"}`), raw(`{"ID":"none"}`)},
		OwnBuilds: 2,
		OwnBuildMutants: []ownBuild{
			{Entry: raw(`{"ID":"expr"}`), Kind: "non-boolean expression"},
			{Entry: raw(`{"ID":"none"}`), Kind: "no overlay replace"},
		},
	}
	if problem != "" || !reflect.DeepEqual(rep, want) {
		t.Errorf("got %+v (%q), want %+v", rep, problem, want)
	}
}
