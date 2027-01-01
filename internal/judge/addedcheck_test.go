package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// An allowed test refactor that adds tests asks for the added-tests check
// (Q58, #1339), and the outcome of that check is the verdict. A refactor that
// adds none, or that is denied, is the verdict itself.
func TestTransitionAddedCheck(t *testing.T) {
	green := State{Result: lang.Green}
	refactor := Allowed("refactor", green)
	weakened := Denied("test-weakened", "a lost mutant")
	added := Allowed("test-added", green)
	problem := Denied("todd-error", "no map")
	for _, tc := range []struct {
		name  string
		after State
		want  Outcome
	}{
		{"a refactor that adds tests", State{Result: lang.Green, AddsTests: true, Refactor: refactor}, Outcome{Next: AddedCheck}},
		{"a refactor that adds none", State{Result: lang.Green, Refactor: refactor}, final(refactor)},
		{"a denied refactor that adds tests", State{Result: lang.Green, AddsTests: true, Refactor: weakened}, final(weakened)},
		{"the added tests are judged", State{Result: lang.Green, AddsTests: true, Refactor: refactor, Added: added}, final(added)},
		{"the added tests could not be judged", State{Result: lang.Green, AddsTests: true, Refactor: refactor, Added: problem}, final(problem)},
		{"adds tests, no refactor check yet", State{Result: lang.Green, AddsTests: true}, Outcome{Next: RunBefore}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Transition(lang.Test, State{}, tc.after); got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
