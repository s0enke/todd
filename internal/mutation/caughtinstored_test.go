package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A mutant whose run the outcome store has goes to no pass-one run (#1739):
// its own run takes the stored outcome, so a helper run of it would be spent
// for nothing. A mutant the store does not have still goes to pass one. The
// first check stores m1's run against test_add, which catches it; in the
// second the helper's report would name m1 survived. Both checks set a file
// of the edit, which the stored run's key holds.
func TestCaughtInPassOneSkipsStored(t *testing.T) {
	root := caughtInRoot(t)
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache = 60*time.Second, t.TempDir()
	stored, fresh := caughtInMutant("m1"), caughtInMutant("m2")
	units := map[string][]lang.Unit{"m1": {{Package: ".", Test: "test_add"}}, "m2": {{Package: ".", Test: "test_weak"}}}
	of := func(m lang.Mutant) []lang.Unit { return units[m.ID] }
	packages, files := map[string]string{".": "."}, map[string]string{"notes.txt": "edited\n"}
	c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root}
	if got, problem := caughtWithCPU(git.Adapter{}, newCaughtPassOne(""), c, nil, root, files, []lang.Mutant{stored}, of); problem != "" || !slices.Equal(got, []bool{true}) {
		t.Fatalf("storing check: caught %v, problem %q; want [true]", got, problem)
	}
	c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root} // a new check on the same store
	c.PassOne = true
	l := newCaughtPassOne("printf 's m1\\nk m2\\n' > report")

	got, problem := caughtWithCPU(git.Adapter{}, l, c, packages, root, files, []lang.Mutant{stored, fresh}, of)

	if problem != "" || !slices.Equal(got, []bool{true, true}) {
		t.Errorf("caught %v, problem %q; want [true true]: m1 from the store, m2 from pass one", got, problem)
	}
	if len(*l.runs) != 1 || len((*l.runs)[0].Mutants) != 1 || (*l.runs)[0].Mutants[0].Mutant != fresh {
		t.Errorf("pass-one runs %+v; want one, of m2 alone", *l.runs)
	}
}
