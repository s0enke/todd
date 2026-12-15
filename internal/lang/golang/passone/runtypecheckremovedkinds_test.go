package main

import (
	"reflect"
	"testing"
)

// A mutant the type check took out of the switch (#1119) does not reach
// the one build's kinds either: run counts it in TypeCheckRemoved and
// reports it there, and the remaining mutants run against the one build.
func TestRunTypeCheckRemovedKinds(t *testing.T) {
	plan := []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}}
	listing := []entry{raw(`{"ID":"a","Diff":"da"}`), raw(`{"ID":"b","Diff":"db"}`)}
	rr := runner{
		baseline:  func(string) string { return "" },
		typeCheck: func([]mutant, string) (map[int]bool, string) { return map[int]bool{1: true}, "" },
		oneBuildKinds: func(p []mutant, _ string) (map[int]fallbackKind, bool) {
			for _, m := range p {
				if m.N == 1 {
					t.Error("the one build got the removed mutant 1; want it filtered out")
				}
			}
			return nil, false
		},
		switched: func(m mutant, _ string) string { return "escaped" },
		mutant: func(m mutant, _ entry, _ string) string {
			t.Errorf("mutant %d built on its own; want it detected or switched", m.N)
			return ""
		},
	}

	rep, problem := run(plan, listing, "calc", 2, rr)
	rep.TypeCheckMs = 0 // timing is not deterministic; TestRunTypeCheckMs pins it

	want := report{
		Escaped:                 []entry{raw(`{"ID":"b","Diff":"db"}`)},
		TypeCheckRemoved:        1,
		TypeCheckRemovedMutants: []entry{raw(`{"ID":"a","Diff":"da"}`)},
	}
	if problem != "" || !reflect.DeepEqual(rep, want) {
		t.Errorf("got %+v (%q), want %+v", rep, problem, want)
	}
}
