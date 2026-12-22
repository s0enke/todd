package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// removalOnRed takes up only a final outcome of an edit that only deletes:
// any other outcome comes back as it went in, though the units would make
// a removal. Transition never passes the "not final" state (a non-final
// outcome of breaksPassing comes with a unit unknown before): the case
// pins the helper's own contract.
func TestRemovalOnRedPassesThrough(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"calc", "TestA"}: true}}
	units := map[lang.UnitID]bool{{"calc", "TestA"}: false}
	ran := map[lang.UnitID]bool{{"calc", "TestA"}: true}
	breaks := final(Denied("breaks-passing-test", "this edit breaks TestA, which passed before it"))
	for name, tc := range map[string]struct {
		o     Outcome
		after State
	}{
		"not final":         {Outcome{Next: RunBeforeFailed}, State{Result: lang.Red, Units: units, Deletion: true, RanDeleted: ran}},
		"not only deleting": {breaks, State{Result: lang.Red, Units: units, RanDeleted: ran}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := removalOnRed(tc.o, before, tc.after); got != tc.o {
				t.Errorf("got %+v, want %+v", got, tc.o)
			}
		})
	}
}
