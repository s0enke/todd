package judge

import (
	"fmt"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

func TestTransition(t *testing.T) {
	notRun := State{}
	red := State{Result: lang.Red}
	green := State{Result: lang.Green}
	unscaffolded := State{Result: lang.Unscaffolded}
	amber := func(cause string) State { return State{Result: lang.Amber, Cause: cause} }
	next := func(n Next) Outcome { return Outcome{Next: n} }
	allow := func(cause string) Outcome { return Outcome{Verdict: Verdict{Verdict: "allow", Cause: cause}} }
	deny := func(cause string) Outcome { return Outcome{Verdict: Verdict{Verdict: "deny", Cause: cause}} }

	for _, tc := range []struct {
		kind          lang.Kind
		before, after State
		want          Outcome
	}{
		// Production edits: before first.
		{lang.Production, notRun, notRun, next(RunBefore)},
		{lang.Production, red, notRun, next(RunAfter)},
		{lang.Production, red, red, allow("red")},
		{lang.Production, red, amber("type-error"), allow("red")},
		{lang.Production, red, unscaffolded, allow("red")},
		{lang.Production, red, green, next(OverImplementedGate)},
		{lang.Production, unscaffolded, notRun, next(RunAfter)},
		{lang.Production, unscaffolded, red, allow("unscaffolded")},
		{lang.Production, unscaffolded, unscaffolded, allow("unscaffolded")},
		{lang.Production, unscaffolded, amber("compile-error"), deny("amber/compile-error")},
		{lang.Production, unscaffolded, green, deny("scaffold-passes")},
		{lang.Production, amber("zero-tests"), notRun, deny("amber/zero-tests")},
		{lang.Production, amber("timeout"), notRun, deny("amber/timeout")},
		{lang.Production, amber("panic"), notRun, next(RunAfter)},
		{lang.Production, amber("panic"), green, deny("amber-passes")},
		{lang.Production, amber("panic"), amber("zero-tests"), deny("amber/zero-tests")},
		{lang.Production, amber("type-error"), amber("timeout"), deny("amber/timeout")},
		{lang.Production, amber("panic"), red, allow("amber")},
		{lang.Production, amber("syntax-error"), unscaffolded, allow("amber")},
		{lang.Production, amber("type-error"), amber("panic"), allow("amber")},
		{lang.Production, green, notRun, next(RunAfter)},
		{lang.Production, green, red, deny("refactor-breaks-tests")},
		{lang.Production, green, amber("panic"), deny("refactor-breaks-tests")},
		{lang.Production, green, green, next(RefactorCheck)},
		// Test edits: after first, before only when after is green.
		{lang.Test, notRun, notRun, next(RunAfter)},
		{lang.Test, notRun, red, allow("red")},
		{lang.Test, notRun, unscaffolded, allow("unscaffolded")},
		{lang.Test, notRun, amber("type-error"), deny("amber/type-error")},
		{lang.Test, notRun, green, next(RunBefore)},
		{lang.Test, red, green, deny("test-passes")},
		{lang.Test, amber("panic"), green, deny("test-passes")},
		{lang.Test, unscaffolded, green, deny("test-passes")},
		{lang.Test, green, green, next(TestRefactorCheck)},
	} {
		name := fmt.Sprintf("%v/%+v->%+v", tc.kind, tc.before, tc.after)
		got := Transition(tc.kind, tc.before, tc.after)
		got.Verdict.Reason = "" // prose is not compared (ADR 0002)
		if got != tc.want {
			t.Errorf("%s: got %+v, want %+v", name, got, tc.want)
		}
	}
}
