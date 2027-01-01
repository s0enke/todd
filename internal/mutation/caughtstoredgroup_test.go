package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// The stored helper report's key is of the whole group, also of the mutants
// whose own run is stored (#1758). The first check's report leaves m3 to its
// own run, which the store then has: the second check's group without m3 still
// finds the report and runs no helper run. The fake's mutants share one diff,
// so m3 has tests of its own: its stored run is no other mutant's.
func TestCaughtStoredReportKeyHoldsStoredRuns(t *testing.T) {
	root := caughtInRoot(t)
	c := caughtStoreConfig(t)
	var heard domaineventtest.Memory
	c.Events = &heard
	weak, add := lang.Unit{Package: ".", Test: "test_weak"}, lang.Unit{Package: ".", Test: "test_add"}
	units := map[string][]lang.Unit{"m1": {weak}, "m2": {add}, "m3": {weak, add}}
	mutants := []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2"), caughtInMutant("m3")}
	l := newCaughtPassOne("printf 'k m1\\ns m2\\n' > report")

	for i := range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root} // a new check on the same store
		got, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, mutants, func(m lang.Mutant) []lang.Unit { return units[m.ID] })
		if problem != "" || !slices.Equal(got, []bool{true, false, true}) {
			t.Fatalf("check %d: caught %v, problem %q; want [true false true]", i+1, got, problem)
		}
	}

	if len(*l.runs) != 1 {
		t.Errorf("%d helper runs; want 1, the second check's from the store", len(*l.runs))
	}
	if hits := caughtReportHits(&heard); len(hits) != 1 || hits[0].Package != "." {
		t.Errorf("store hits %v; want one of package .", hits)
	}
}

// A package whose mutants all have a stored own run gets no pass one (#1758):
// no helper run and no PassOneCaught event. The first check's report names
// neither mutant, so both own runs are stored.
func TestCaughtAllRunsStoredNoPassOne(t *testing.T) {
	root := caughtInRoot(t)
	c := caughtStoreConfig(t)
	var heard domaineventtest.Memory
	c.Events = &heard
	units := map[string][]lang.Unit{"m1": {{Package: ".", Test: "test_weak"}}, "m2": {{Package: ".", Test: "test_add"}}}
	l := newCaughtPassOne(": > report")

	for i := range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root} // a new check on the same store
		got, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, func(m lang.Mutant) []lang.Unit { return units[m.ID] })
		if problem != "" || !slices.Equal(got, []bool{false, true}) {
			t.Fatalf("check %d: caught %v, problem %q; want [false true] from the own runs", i+1, got, problem)
		}
	}

	if events := eventsOf[domainevent.PassOneCaught](&heard); len(*l.runs) != 1 || len(events) != 1 {
		t.Errorf("%d helper runs, %d PassOneCaught events; want 1 each, of the first check", len(*l.runs), len(events))
	}
}
