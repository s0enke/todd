package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A retry finds the helper's report of a test with lines run by a child
// process (#2018, #1972): Caught asks no mutant by a child, a report where
// every mutant is killed or escaped is stored, and its key is the same for a
// test with and without such lines.
func TestCaughtByChild(t *testing.T) {
	root := caughtInRoot(t)
	c := caughtStoreConfig(t)
	child := []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2, Child: true}}}}
	own := []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}}}
	l := newCaughtPassOne("printf 'k m1\\ns m2\\n' > report")

	for i, units := range [][]lang.Unit{child, child, own} {
		c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root} // a new check on the same store
		got, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, func(lang.Mutant) []lang.Unit { return units })
		if problem != "" || !slices.Equal(got, []bool{true, false}) {
			t.Fatalf("check %d: caught %v, problem %q; want [true false] from the report", i+1, got, problem)
		}
	}

	if len(*l.runs) != 1 {
		t.Errorf("%d helper runs; want 1, the later checks' from the store", len(*l.runs))
	}
	for _, m := range (*l.runs)[0].Mutants {
		if len(m.ByChild) != 0 {
			t.Errorf("%s by child %v; want none", m.Mutant.ID, m.ByChild)
		}
	}
}

// The key of Caught's stored report has no part for the tests that reach a
// mutant through a child process (#2018).
func TestCaughtCommandByChild(t *testing.T) {
	run := lang.PassOneRun{Mutants: []lang.PassOneMutant{{Mutant: lang.Mutant{ID: "m1"}, Tests: []string{"b", "a"}, ByChild: []string{"b"}}}}

	got := caughtCommand(newCaughtPassOne(""), "pkg", run)(nil)

	if want := []string{"pass-one caught", "fp", "pkg", "m1", "a b"}; !slices.Equal(got, want) {
		t.Errorf("key %q; want %q", got, want)
	}
}
