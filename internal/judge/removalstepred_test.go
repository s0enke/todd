package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A removal step that its check allowed is allowed red when the tests stay
// red after it (#1340). A denied step, and the allowed end of a removal, keep
// the verdict of the check.
func TestTransitionRemovalStepOutcome(t *testing.T) {
	allowed := Allowed("refactor", State{Result: lang.Green})
	weakened := Denied("test-weakened", "a lost mutant")
	for _, tc := range []struct {
		name    string
		after   lang.Result
		outcome Verdict
		want    Verdict
	}{
		{"allowed, the tests stay red", lang.Red, allowed, Allowed("red", State{Result: lang.Red})},
		{"denied, the tests stay red", lang.Red, weakened, weakened},
		{"allowed, the tests pass", lang.Green, allowed, allowed},
		{"denied, the tests pass", lang.Green, weakened, weakened},
	} {
		t.Run(tc.name, func(t *testing.T) {
			after := State{Result: tc.after, RemovalTests: true, Weakened: Allow("red"), Refactor: tc.outcome}
			if got := Transition(lang.Test, State{}, after); got != final(tc.want) {
				t.Errorf("got %+v, want %+v", got, final(tc.want))
			}
		})
	}
}
