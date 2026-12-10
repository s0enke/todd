package judge

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A rerun that stopped at the first passing package (#418) leaves the units
// it never reached without a result before: they did not run, so they did
// not fail.
func TestReranStoppedLeavesUnreachedAbsent(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"r", "TestC"}: false}}

	got := ReranStopped(before, map[lang.UnitID]bool{{"p", "TestA"}: true})

	if want := map[lang.UnitID]bool{{"r", "TestC"}: false, {"p", "TestA"}: true}; !maps.Equal(got.Units, want) {
		t.Errorf("got %v, want %v", got.Units, want)
	}
}
