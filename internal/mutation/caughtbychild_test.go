package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// Caught's helper run names, beside a mutant's tests, those of them that
// reach its statement's line through a child process (#1740).
func TestCaughtByChild(t *testing.T) {
	root := caughtInRoot(t)
	units := []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}, {File: "calc.toy", From: 1, To: 1, Child: true}}},
		{Package: ".", Test: "test_weak", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2, Child: true}}},
	}
	c := runner.LoadConfig()
	c.PassOne = true
	l := newCaughtPassOne("printf 'k m1\\n' > report")

	_, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1")}, func(lang.Mutant) []lang.Unit { return units })

	if problem != "" || len(*l.runs) != 1 || !slices.Equal((*l.runs)[0].Mutants[0].ByChild, []string{"test_weak"}) {
		t.Errorf("runs %+v, problem %q; want one with m1 by test_weak's child", *l.runs, problem)
	}
}

// The key of Caught's stored report tells which tests reach a mutant through
// a child process (#1740), in any order; a mutant none reaches so keeps the
// key it had, so its old reports stay hits.
func TestCaughtCommandByChild(t *testing.T) {
	argv := func(byChild ...string) []string {
		run := lang.PassOneRun{Mutants: []lang.PassOneMutant{{Mutant: lang.Mutant{ID: "m1"}, Tests: []string{"b", "a"}, ByChild: byChild}}}
		return caughtCommand(newCaughtPassOne(""), "pkg", run)(nil)
	}
	for _, tc := range []struct {
		byChild, want []string
	}{
		{nil, []string{"pass-one caught", "fp", "pkg", "m1", "a b"}},
		{[]string{"b"}, []string{"pass-one caught", "fp", "pkg", "m1", "a b", "by child", "b"}},
		{[]string{"b", "a"}, []string{"pass-one caught", "fp", "pkg", "m1", "a b", "by child", "a b"}},
	} {
		if got := argv(tc.byChild...); !slices.Equal(got, tc.want) {
			t.Errorf("by child %v: %q; want %q", tc.byChild, got, tc.want)
		}
	}
}
