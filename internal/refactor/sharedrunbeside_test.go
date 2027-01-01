package refactor

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// sharedRunNamed is a lastGreenRun that misses mutant, one in function fn:
// as the mutation tool, only in a run of fn or of the whole package.
type sharedRunNamed struct {
	mutant lang.Mutant
	fn     string
}

func (sharedRunNamed) none(map[string]cycle.Target) bool { return false }

func (f sharedRunNamed) passOne(targets map[string]cycle.Target, _ lang.Language, _ runner.Config, _ string, _ map[string]string, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	t, ok := targets["."]
	if ok && (len(t.Funcs) == 0 || slices.Contains(t.Funcs, f.fn)) && keep(f.mutant) {
		return []lang.Mutant{f.mutant}, ""
	}
	return nil, ""
}

// A line outside every function makes test_a's target the whole package
// (#1825). Joined with another changed file's target, which names ready
// alone, it still covers ready, and test_a is judged on it (#1799, Q117): it
// lost its check of ready, which test_b never made.
func TestSharedRunJudgesFunctionsBesideLinesOutside(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":   sinceCalc,
		"init.toy":   "ready() {\n\techo yes\n}\nset=1\n",
		"a_test.toy": ". ./calc.toy\n. ./init.toy\ntest_a() {\n\tready && [ \"$(sub 3 2)\" = 1 ]\n}\n",
		"b_test.toy": ". ./init.toy\ntest_b() {\n\tready\n}\n",
	})
	ready := lang.Block{File: "init.toy", From: 2, To: 2}
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_a", Ran: []lang.Block{ready, {File: "init.toy", From: 4, To: 4}, {File: "calc.toy", From: 5, To: 5}}},
		{Package: ".", Test: "test_b", Ran: []lang.Block{ready}},
	}}
	was := func(_ map[string]string, missed []lang.Mutant, _ func(lang.Unit) bool) (map[lang.Mutant]bool, string) {
		at := map[lang.Mutant]bool{}
		for _, m := range missed {
			at[m] = true
		}
		return at, ""
	}
	confirm := func(_ map[string]string, lost []lang.Mutant, _ func(lang.Unit) bool) ([]lang.Mutant, string) {
		return lost, ""
	}
	fake := sharedRunNamed{lang.Mutant{File: "init.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo yes\n+:\n"}, "ready"}
	a, b := editedTests{".", []string{"test_a"}}, editedTests{".", []string{"test_b"}}
	c, edited := headConfig(), map[string]string{}

	run := sharedRun(fake, toy.Toy{}, c, root, edited, cov, []editedTests{a, b})
	got := judge.OfLost(lostSinceIn(runwire.Broker, git.Adapter{}, toy.Toy{}, run, c, root, edited, a.pkg, a.tests, cov, was, confirm))

	if got.Cause != "test-weakened" {
		t.Errorf("got %s %s: %s, want test-weakened", got.Verdict, got.Cause, got.Reason)
	}
}
