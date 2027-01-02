package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The verdict of a check that made a start holds the result of the start, and
// a deny says so in its reason (#1700). The hint of an allow says it with
// StartLine.
func TestWithStart(t *testing.T) {
	const line = "todd made a start: it had not seen the code on disk, so it ran the tests before it judged this edit. Result of the start: "
	amber := State{Result: lang.Amber, Cause: "compile-error"}
	for _, tc := range []struct {
		name  string
		v     Verdict
		start string
		want  Verdict
	}{
		{"deny", Denied("c", "why"), State{Result: lang.Green}.Word(),
			Verdict{Verdict: "deny", Cause: "c", Reason: "why\n" + line + "green.", Start: "green"}},
		{"deny, amber", Denied("c", "why"), amber.Word(),
			Verdict{Verdict: "deny", Cause: "c", Reason: "why\n" + line + "amber/compile-error.", Start: "amber/compile-error"}},
		{"allow", Allow("c"), "red", Verdict{Verdict: "allow", Cause: "c", Start: "red"}},
		{"no start", Denied("c", "why"), "", Denied("c", "why")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.v.WithStart(tc.start); got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
	// The failures of a red start count (#1703).
	if got, want := StartLine("red"), line+"red. The failures of this tree count: the tree is red until each test passes."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
