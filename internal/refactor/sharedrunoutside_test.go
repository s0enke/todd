package refactor

import (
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

// sharedRunOutside is a lastGreenRun that misses mutant, one outside every
// function: as the mutation tool, only in a run of the whole package.
type sharedRunOutside struct{ mutant lang.Mutant }

func (sharedRunOutside) none(map[string]cycle.Target) bool { return false }

func (f sharedRunOutside) passOne(targets map[string]cycle.Target, _ lang.Language, _ runner.Config, _ string, _ map[string]string, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	if t, ok := targets["."]; ok && len(t.Funcs) == 0 && keep(f.mutant) {
		return []lang.Mutant{f.mutant}, ""
	}
	return nil, ""
}

// A file whose tests ran a function and a line outside every function is
// judged on that line's mutants too in a run shared with another changed
// file (#1799, #1825, Q117): test_a lost its check of ready, which test_b
// never made.
func TestSharedRunJudgesLinesOutsideFunctions(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":   sinceCalc,
		"init.toy":   "ready=1\n",
		"a_test.toy": ". ./calc.toy\n. ./init.toy\ntest_a() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n",
		"b_test.toy": ". ./init.toy\ntest_b() {\n\t:\n}\n",
	})
	ready := lang.Block{File: "init.toy", From: 1, To: 1}
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_a", Ran: []lang.Block{ready, {File: "calc.toy", From: 5, To: 5}}},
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
	fake := sharedRunOutside{lang.Mutant{File: "init.toy", Line: 1, Mutator: "statement/remove", Diff: "@@ -1 +1 @@\n-ready=1\n+:\n"}}
	a, b := editedTests{".", []string{"test_a"}}, editedTests{".", []string{"test_b"}}
	c, edited := headConfig(), map[string]string{}

	run := sharedRun(fake, toy.Toy{}, c, root, edited, cov, []editedTests{a, b})
	got := judge.OfLost(lostSinceIn(runwire.Broker, git.Adapter{}, toy.Toy{}, run, c, root, edited, a.pkg, a.tests, cov, was, confirm))

	if got.Cause != "test-weakened" {
		t.Errorf("got %s %s: %s, want test-weakened", got.Verdict, got.Cause, got.Reason)
	}
}
