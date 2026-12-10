package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A production edit that takes a green tree to red names the way out of
// a removal (#1002): one that does more than delete, where a deletion
// could be judged, is told to only delete; a deletion that broke a test
// that never ran a deleted line names that test. Where no deletion could
// be judged, the deny is as before.
func TestRemovalHint(t *testing.T) {
	broken := map[lang.UnitID]bool{{"calc", "TestB"}: false, {"calc", "TestA"}: false, {"calc", "TestOk"}: true}
	for name, tc := range map[string]struct {
		after  State
		reason string
	}{
		"more than a deletion": {State{Result: lang.Red, Units: broken, RemovalJudged: true},
			"after this edit calc TestA, calc TestB fail: a refactor must keep them passing. Removing a feature? Make this edit only delete, then delete the tests that go red."},
		"not judged": {State{Result: lang.Red, Units: broken},
			"after this edit calc TestA, calc TestB fail: a refactor must keep them passing"},
		"tests that never ran a deleted line": {State{Result: lang.Red, Units: broken, RemovalJudged: true, Deletion: true, RanDeleted: map[lang.UnitID]bool{}},
			"after this edit calc TestA, calc TestB fail: a refactor must keep them passing. calc TestA, calc TestB broke but never ran the deleted lines: this edit does more than remove."},
	} {
		t.Run(name, func(t *testing.T) {
			got := Transition(lang.Production, State{Result: lang.Green}, tc.after)

			if want := final(Denied("refactor-breaks-tests", tc.reason)); got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}
