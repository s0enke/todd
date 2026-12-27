package main

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// The hint leads with the tests' result after the edit, in capitals, and
// says the step in words (#1451): the cause alone reads as the tree's state.
func TestStepHint(t *testing.T) {
	const stub = "\nnext: if the build misses new production code, add only a stub that builds, so that a test fails on an assertion. Then write the real code." +
		"\nA production edit from amber straight to green is denied, unless the test files are those of the last green."
	const finish = "\nnext: if a new test waits for this code, add only a stub that builds, so that the test fails on an assertion. Then write the real code." +
		"\nIf this is a refactor and no test file changed, finish the change: a stub would break passing tests." +
		"\nA production edit from amber straight to green is denied, unless the test files are those of the last green."
	const removal = "Removal: calc test_sub went red. Next: delete exactly these tests, or the lines in them that pin the removed behaviour."
	for _, c := range []struct {
		name         string
		kind         lang.Kind
		cause, after string
		reason       string
		want         string
	}{
		{"production, still red", lang.Production, "red", "red", "", "todd allow · tests now: RED (red phase: a test still fails; make it pass next)"},
		{"production, red to green", lang.Production, "red", "green", "", "todd allow · tests now: GREEN (the failing test passes: cycle closed)"},
		{"a red test", lang.Test, "red", "red", "", "todd allow · tests now: RED (red phase: a test fails after this test edit)"},
		{"a red test taken back", lang.Test, "red", "green", "", "todd allow · tests now: GREEN (the tests pass again: cycle closed)"},
		{"refactor", lang.Production, "refactor", "green", "", "todd allow · tests now: GREEN (refactor)"},
		{"test edit, also from red", lang.Test, "refactor", "green", "", "todd allow · tests now: GREEN (no detection was lost)"},
		{"test added", lang.Test, "test-added", "green", "", "todd allow · tests now: GREEN (test-added)"},
		{"amber to red", lang.Production, "amber", "red", "", "todd allow · tests now: RED (red phase: a test fails; make it pass next)"},
		{"test edit, no build", lang.Test, "amber", "amber/compile-error", "", "todd allow · tests now: AMBER (the code does not build)" + stub},
		{"production, no build", lang.Production, "amber", "amber/compile-error", "", "todd allow · tests now: AMBER (the code does not build)" + finish},
		{"another amber", lang.Test, "amber", "amber/panic", "", "todd allow · tests now: AMBER (panic)"},
		{"red with a cause", lang.Test, "red", "red/package-failed", "", "todd allow · tests now: RED (package-failed)"},
		{"removal", lang.Production, "removal", "red", removal, "todd allow · tests now: RED (removal)\n" + removal},
		{"removal, no build", lang.Production, "removal", "amber/compile-error", removal, "todd allow · tests now: AMBER (removal)\n" + removal},
		{"no run", lang.Test, "code-unchanged", "", "", "todd allow · tests now: NOT RUN (code-unchanged)"},
		{"committed content", lang.Test, "committed-content", "", "", "todd allow · tests now: NOT JUDGED (committed-content)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := stepHint(c.kind, judge.Verdict{Verdict: "allow", Cause: c.cause, Reason: c.reason, After: c.after}); got != c.want {
				t.Errorf("got\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}
