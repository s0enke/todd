package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A refactor-breaks-tests deny says why the removal route was not taken
// (#1297): the edited file differs from the last green's map, so whether
// the edit only deletes could not be told.
func TestRemovalHintStaleFile(t *testing.T) {
	broken := map[lang.UnitID]bool{{"calc", "TestA"}: false}
	after := State{Result: lang.Red, Units: broken, RemovalStale: "calc/refactor.go"}

	got := Transition(lang.Production, State{Result: lang.Green}, after)

	want := final(Denied("refactor-breaks-tests", "after this edit calc TestA fail: a refactor must keep them passing. Not judged as a removal: calc/refactor.go differs from the last green (changed since by a commit, a checkout or another branch)."))
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
