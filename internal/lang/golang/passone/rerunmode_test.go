package main

import (
	"reflect"
	"sync"
	"testing"
)

// rerunModeRun runs a plan of a fast mutant and one that times out in the
// queue under rerun mode reruns, and counts each mutant's runs.
func rerunModeRun(t *testing.T, reruns string) (report, map[string]int) {
	t.Helper()
	plan := []mutant{{N: 1, ID: "fast"}, {N: 2, ID: "slow"}}
	listing := []entry{raw(`{"ID":"fast"}`), raw(`{"ID":"slow"}`)}
	var mu sync.Mutex
	calls := map[string]int{}
	rr := runner{
		baseline: func(string) string { return "" },
		mutant: func(m mutant, _ entry, _ string) string {
			mu.Lock()
			defer mu.Unlock()
			calls[m.ID]++
			if m.ID == "slow" {
				return "timedout"
			}
			return "escaped"
		},
		reruns: reruns,
	}
	rep, problem := run(plan, listing, "calc", 2, rr)
	if problem != "" {
		t.Fatal(problem)
	}
	return rep, calls
}

// Deferred, a mutant that timed out in the queue is not rerun inside the
// helper: the report lists it as timed out, and todd reruns it once no
// other package of pass one runs (#1427).
func TestRunDefersTimeouts(t *testing.T) {
	rep, calls := rerunModeRun(t, "defer")

	want := report{Escaped: []entry{raw(`{"ID":"fast"}`)}, TimedOut: []entry{raw(`{"ID":"slow"}`)}}
	if !reflect.DeepEqual(rep, want) {
		t.Errorf("got %+v, want %+v", rep, want)
	}
	if calls["slow"] != 1 {
		t.Errorf("slow ran %d times, want once: no rerun in the helper", calls["slow"])
	}
}

// Alone, the run is todd's rerun of a package's timed-out mutants: a
// timeout again is a hang, detected (Q77), with no rerun after it (#1427).
func TestRunAloneKillsATimeout(t *testing.T) {
	rep, calls := rerunModeRun(t, "alone")

	want := report{Killed: []entry{raw(`{"ID":"slow"}`)}, Escaped: []entry{raw(`{"ID":"fast"}`)}}
	if !reflect.DeepEqual(rep, want) {
		t.Errorf("got %+v, want %+v", rep, want)
	}
	if calls["slow"] != 1 {
		t.Errorf("slow ran %d times, want once", calls["slow"])
	}
}
