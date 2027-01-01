package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A test edit after which the tests stay red is allowed red, unless it
// only deletes inside the tests a removal broke (#1028): then it is judged
// against the last green too, as the end of a removal is.
func TestRemovalRedStep(t *testing.T) {
	for name, tc := range map[string]struct {
		after State
		want  Outcome
	}{
		"inside the broken tests": {State{Result: lang.Red, RemovalTests: true, Weakened: Allow("red")}, Outcome{Next: RemovalStep}},
		"another test edit":       {State{Result: lang.Red, Weakened: Allow("red")}, final(Allowed("red", State{Result: lang.Red}))},
	} {
		t.Run(name, func(t *testing.T) {
			if got := Transition(lang.Test, State{}, tc.after); got.Next != tc.want.Next || got.Verdict.Verdict != tc.want.Verdict.Verdict || got.Verdict.Cause != tc.want.Verdict.Cause {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
