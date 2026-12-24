package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// caughtAfterStored is Caught of m1 and m2 with pass one, in a check after
// one that stored m1's own run; the pass-one runs are l's.
func caughtAfterStored(t *testing.T, l caughtPassOne, packages map[string]string, units map[string][]lang.Unit) []bool {
	t.Helper()
	root := caughtInRoot(t)
	c := caughtStoreConfig(t)
	of := func(m lang.Mutant) []lang.Unit { return units[m.ID] }
	c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root}
	if _, problem := Caught(git.Adapter{}, l, c, nil, root, nil, []lang.Mutant{caughtInMutant("m1")}, of); problem != "" {
		t.Fatalf("storing check: problem %q", problem)
	}
	c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root} // a new check on the same store
	got, problem := Caught(git.Adapter{}, l, c, packages, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, of)
	if problem != "" {
		t.Fatalf("problem %q", problem)
	}
	return got
}

// A mutant whose own run is stored gives the helper run no unit to time
// (#1758): m1's test has no CPU time in the map, and m2 still gets its run, at
// the CPU limit of its own test.
func TestCaughtStoredRunSetsNoCPULimit(t *testing.T) {
	weak := lang.Unit{Package: ".", Test: "test_weak", CPU: 1e9}
	l := newCaughtPassOne("printf 'k m2\\n' > report")

	got := caughtAfterStored(t, l, map[string]string{".": "."}, map[string][]lang.Unit{"m1": {{Package: ".", Test: "test_add"}}, "m2": {weak}})

	if !slices.Equal(got, []bool{true, true}) {
		t.Errorf("caught %v; want [true true], m2 from the report", got)
	}
	if want := runner.CPULimit([]lang.Unit{weak}); len(*l.runs) != 1 || (*l.runs)[0].CPULimit != want {
		t.Errorf("runs %+v; want one, at the CPU limit %v", *l.runs, want)
	}
}

// A package whose mutants' own runs are all stored gets no helper run, and
// the package after it still gets its own (#1758). toy's command names no
// package, so m2 has another test than m1: m1's stored run is not its own.
func TestCaughtStoredPackageKeepsTheNext(t *testing.T) {
	l := newCaughtPassOne("printf 'k m2\\n' > report")

	got := caughtAfterStored(t, l, map[string]string{".": ".", "other": "other"}, map[string][]lang.Unit{"m1": {{Package: ".", Test: "test_add", CPU: 1e9}}, "m2": {{Package: "other", Test: "test_weak", CPU: 1e9}}})

	if !slices.Equal(got, []bool{true, true}) {
		t.Errorf("caught %v; want [true true], m2 from the report", got)
	}
	if !slices.Equal(*l.pkgs, []string{"other"}) {
		t.Errorf("helper runs of %q; want other alone", *l.pkgs)
	}
}
