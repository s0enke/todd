package judge

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A rerun that stopped at the first passing package (#418) gives a rerun
// unit no result before only if it is a package the run never reached: a
// named unit or a package with a result there and none of its own did not
// fail to build, as in Reran.
func TestReranReachedLeavesUnreachedPackagesAbsent(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"s", "TestZ"}: true}}
	after := State{Result: lang.Red, Units: map[lang.UnitID]bool{
		{"p", ""}: false, {"q", ""}: false, {"r", "TestN"}: false, {"s", "TestZ"}: false}}

	got := ReranReached(before, after, map[lang.UnitID]bool{{"p", "TestA"}: true})

	want := map[lang.UnitID]bool{{"s", "TestZ"}: true, {"p", "TestA"}: true, {"p", ""}: false, {"r", "TestN"}: false}
	if !maps.Equal(got.Units, want) {
		t.Errorf("got %v, want %v", got.Units, want)
	}
}
