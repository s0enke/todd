package main

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// The adapter reads the records from the report as the helper writes it
// (#2068): each side has a struct of its own for them, and this test joins
// them. The record of a mutant that read nothing (b) stays a record, and a
// mutant without a record (c) has none.
func TestTheAdapterReadsTheHelpersRecords(t *testing.T) {
	rep, problem := run([]mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}, {N: 3, ID: "c"}}, []entry{raw(`{"ID":"a"}`), raw(`{"ID":"b"}`), raw(`{"ID":"c"}`)}, "calc", 1, runner{
		mutant: func(mutant, entry, string) string { return "killed" },
		reads: func() map[string]*reads {
			return map[string]*reads{
				"a": {Files: []string{"f"}, Dirs: []string{"d"}, Stats: []string{"s"}, Programs: []string{"/p"}},
				"b": {},
			}
		},
	})
	if problem != "" {
		t.Fatal(problem)
	}
	b, err := json.Marshal(rep)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]*lang.Reads{
		"a": {Files: []string{"f"}, Dirs: []string{"d"}, Stats: []string{"s"}, Programs: []string{"/p"}},
		"b": {},
	}
	if got := (golang.Go{}).MutantReads(b); !reflect.DeepEqual(got, want) {
		t.Errorf("the adapter reads %+v from %s, want %+v", got, b, want)
	}
}
