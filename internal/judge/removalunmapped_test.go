package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A refactor-breaks-tests deny without a map of the last green, e.g. after
// an environment change, names the step that builds one (#1833, Q135).
func TestRemovalHintWithoutAMapNamesTheWayOut(t *testing.T) {
	broken := map[lang.UnitID]bool{{"calc", "TestA"}: false}
	after := State{Result: lang.Red, Units: broken, RemovalUnmapped: true}

	got := Transition(lang.Production, State{Result: lang.Green}, after)

	want := final(Denied("refactor-breaks-tests", "after this edit calc TestA fail: a refactor must keep them passing. Not judged as a removal: todd has no map of the last green in this environment. Removing a feature? Make a green edit that changes production code, more than its comments (it maps the tree), then make this edit again (#1833)."))
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
