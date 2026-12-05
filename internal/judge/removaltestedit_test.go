package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A test edit that takes a red tree to green is denied test-passes, unless
// it only deletes inside the tests a removal broke (#1001): then the
// weakened-test check judges it, as a test refactor.
func TestRemovalTestEdit(t *testing.T) {
	for name, tc := range map[string]struct {
		after State
		want  Outcome
	}{
		"inside the broken tests": {State{Result: lang.Green, RemovalTests: true}, Outcome{Next: TestRefactorCheck}},
		"another test edit": {State{Result: lang.Green},
			final(Denied("test-passes", "test passes without new code: a new or changed test must fail on an assertion first"))},
	} {
		t.Run(name, func(t *testing.T) {
			if got := Transition(lang.Test, State{Result: lang.Red}, tc.after); got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
