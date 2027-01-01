package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A production edit whose check ended at its dirty run (#606) is allowed
// amber: the units that failed there and have no result before the edit wait
// for the skip base (Q119), so no rerun of the tree before is asked for.
func TestTransitionEndedAtDirtyAllowsAmber(t *testing.T) {
	before := State{Result: lang.Amber, Cause: "compile-error"}
	after := State{Result: lang.Amber, Cause: "compile-error", Units: map[lang.UnitID]bool{{"p", ""}: false}, EndedAtDirty: true}

	if got, want := Transition(lang.Production, before, after), final(Allowed("amber", after)); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
