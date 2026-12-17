package main

import (
	"reflect"
	"testing"
)

// A mutant its CPU limit ended in the queue is a detection without a rerun
// alone (#1047): a spin burns its CPU budget at any load, so running it
// alone would only spin again.
func TestRunCPULimitNoRerun(t *testing.T) {
	calls := 0
	rr := runner{
		baseline: func(string) string { return "" },
		mutant: func(mutant, entry, string) string {
			calls++
			return "cpulimit"
		},
	}

	rep, problem := run([]mutant{{N: 1, ID: "spin"}}, []entry{raw(`{"ID":"spin"}`)}, "calc", 1, rr)

	want := report{Killed: []entry{raw(`{"ID":"spin"}`)}, CPULimited: 1}
	if problem != "" || !reflect.DeepEqual(rep, want) || calls != 1 {
		t.Errorf("got %+v (%q) after %d runs, want %+v after one run", rep, problem, calls, want)
	}
}
