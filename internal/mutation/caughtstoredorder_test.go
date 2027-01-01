package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// The stored helper report's key holds no order (#1096): the callers take
// their mutants and a mutant's tests from maps, so a retry gives them in
// another order. The second check gives the mutants reversed and m2's tests
// reversed, and still finds the report.
func TestCaughtStoredReportKeyHoldsNoOrder(t *testing.T) {
	root := caughtInRoot(t)
	c := caughtStoreConfig(t)
	var heard domaineventtest.Memory
	c.Events = &heard
	l := newCaughtPassOne("printf 'k m1\\ns m2\\n' > report")
	for _, run := range []struct {
		mutants []lang.Mutant
		units   map[string][]lang.Unit
	}{
		{[]lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, map[string][]lang.Unit{"m1": {{Package: ".", Test: "test_weak"}}, "m2": {{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_weak"}}}},
		{[]lang.Mutant{caughtInMutant("m2"), caughtInMutant("m1")}, map[string][]lang.Unit{"m1": {{Package: ".", Test: "test_weak"}}, "m2": {{Package: ".", Test: "test_weak"}, {Package: ".", Test: "test_add"}}}},
	} {
		c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root}
		if _, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, run.mutants, func(m lang.Mutant) []lang.Unit { return run.units[m.ID] }); problem != "" {
			t.Fatalf("problem %q", problem)
		}
	}

	if len(*l.runs) != 1 {
		t.Errorf("%d helper runs; want 1, the second check's from the store", len(*l.runs))
	}
	if hits := caughtReportHits(&heard); len(hits) != 1 || hits[0].Package != "." {
		t.Errorf("store hits %v; want one of package .", hits)
	}
}
