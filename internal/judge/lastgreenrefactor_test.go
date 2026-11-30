package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A refactor may pass through broken code (#643): a production edit takes a
// green tree into amber/compile-error, and the edit back to green goes to
// the refactor check while every test file is the last green's. Into any
// other amber, a production edit stays refactor-breaks-tests; with a test
// changed since the last green, green after amber stays amber-passes. A
// test edit from green into amber/compile-error is allowed as before.
func TestRefactorThroughBrokenCode(t *testing.T) {
	green := State{Result: lang.Green}
	broken := State{Result: lang.Amber, Cause: "compile-error"}
	for _, tc := range []struct {
		name          string
		kind          lang.Kind
		before, after State
		want          Outcome
	}{
		{"into broken code", lang.Production, green, broken, final(Allowed("amber", broken))},
		{"into a panic", lang.Production, green, State{Result: lang.Amber, Cause: "panic"},
			final(Denied("refactor-breaks-tests", "after this edit the tests are not green (amber/panic): a refactor must keep them passing"))},
		{"a test edit into broken code", lang.Test, green, broken, final(Allowed("amber", broken))},
		{"still broken, tests the last green's", lang.Production, broken, State{Result: lang.Amber, Cause: "compile-error", TestsAtLastGreen: true},
			final(Allowed("amber", State{Result: lang.Amber, Cause: "compile-error", TestsAtLastGreen: true}))},
		{"back to green, tests the last green's", lang.Production, broken, State{Result: lang.Green, TestsAtLastGreen: true}, Outcome{Next: RefactorCheck}},
		{"back to green, a test changed", lang.Production, broken, green,
			final(Denied("amber-passes", "this edit takes the tests from amber straight to green, so red was skipped: first fix the build so a test fails on an assertion, then make it pass"))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Transition(tc.kind, tc.before, tc.after)

			if got.Next != tc.want.Next || got.Verdict.Verdict != tc.want.Verdict.Verdict || got.Verdict.Cause != tc.want.Verdict.Cause || got.Verdict.Reason != tc.want.Verdict.Reason {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
