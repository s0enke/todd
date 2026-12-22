package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// CaughtCounted counts the store hits, not the mutants that ran (#1739):
// m1 takes its stored run, m2 and m3 run, and m3's run catches it.
func TestCaughtCountedHitsApartFromRuns(t *testing.T) {
	root := caughtInRoot(t)
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.PassOne = 60*time.Second, t.TempDir(), false
	units := map[string][]lang.Unit{
		"m1": {{Package: ".", Test: "test_add"}},
		"m2": {{Package: ".", Test: "test_weak"}},
		"m3": {{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_weak"}},
	}
	of := func(m lang.Mutant) []lang.Unit { return units[m.ID] }
	c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root}
	if got, problem := Caught(git.Adapter{}, newCaughtPassOne(""), c, nil, root, nil, []lang.Mutant{caughtInMutant("m1")}, of); problem != "" || !slices.Equal(got, []bool{true}) {
		t.Fatalf("storing check: caught %v, problem %q; want [true]", got, problem)
	}
	c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root} // a new check on the same store

	got, settled, stored, problem := CaughtCounted(git.Adapter{}, newCaughtPassOne(""), c, nil, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2"), caughtInMutant("m3")}, of)

	if problem != "" || !slices.Equal(got, []bool{true, false, true}) || settled != 0 || stored != 1 {
		t.Errorf("caught %v, settled %d, stored %d, problem %q; want [true false true], 0 settled, 1 stored", got, settled, stored, problem)
	}
}
