package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A test edit has no result before it (#755): Reran then holds the rerun's
// results, as it does for a before that ran.
func TestReranWithoutABefore(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Reran panicked: %v", r)
		}
	}()
	after := State{Result: 2, Units: map[lang.UnitID]bool{{"p", "TestOther"}: false}}

	got := Reran(State{}, after, map[lang.UnitID]bool{{"p", "TestOther"}: true})

	if !got.Units[lang.UnitID{"p", "TestOther"}] {
		t.Errorf("units %v, want p TestOther passed", got.Units)
	}
}
