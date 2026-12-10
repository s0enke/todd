package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// On a green tree, a production edit that only deletes and turns tests red
// is a removal when every failed test ran a line it deleted (#1000):
// allowed, naming the tests to delete next. An edit that does more, a
// failed test that ran no deleted line, amber, or no failed test known is
// denied as before.
func TestRemoval(t *testing.T) {
	broken := map[lang.UnitID]bool{{"calc", "TestD"}: false, {"calc", "TestB"}: false, {"calc", "TestA"}: false, {"calc", "TestC"}: false, {"calc", "TestOk"}: true}
	ran := map[lang.UnitID]bool{{"calc", "TestA"}: true, {"calc", "TestB"}: true, {"calc", "TestC"}: true, {"calc", "TestD"}: true}
	denied := Denied("refactor-breaks-tests", "after this edit calc TestA, calc TestB, calc TestC, calc TestD fail: a refactor must keep them passing")
	for name, tc := range map[string]struct {
		after State
		want  Verdict
	}{
		"a removal": {State{Result: lang.Red, Units: broken, Deletion: true, RanDeleted: ran},
			Verdict{Verdict: "allow", Cause: "removal", After: "red", Reason: "Removal: calc TestA, calc TestB, calc TestC, calc TestD went red. Next: delete exactly these tests, or the lines in them that pin the removed behaviour."}},
		"one test": {State{Result: lang.Red, Units: map[lang.UnitID]bool{{"calc", "TestA"}: false, {"calc", "TestOk"}: true}, Deletion: true, RanDeleted: ran},
			Verdict{Verdict: "allow", Cause: "removal", After: "red", Reason: "Removal: calc TestA went red. Next: delete exactly these tests, or the lines in them that pin the removed behaviour."}},
		"an edit that does more": {State{Result: lang.Red, Units: broken, RanDeleted: ran}, denied},
		"a test that ran no deleted line": {State{Result: lang.Red, Units: broken, Deletion: true, RanDeleted: map[lang.UnitID]bool{{"calc", "TestA"}: true, {"calc", "TestB"}: true, {"calc", "TestC"}: true}},
			Denied("refactor-breaks-tests", "after this edit calc TestA, calc TestB, calc TestC, calc TestD fail: a refactor must keep them passing. calc TestD broke but never ran the deleted lines: this edit does more than remove.")},
		"amber": {State{Result: lang.Amber, Cause: "panic", Units: broken, Deletion: true, RanDeleted: ran},
			Denied("refactor-breaks-tests", "after this edit calc TestA, calc TestB, calc TestC, calc TestD fail (amber/panic): a refactor must keep them passing")},
		"no failed test known": {State{Result: lang.Red, Deletion: true, RanDeleted: ran},
			Denied("refactor-breaks-tests", "after this edit the tests are not green: a refactor must keep them passing")},
	} {
		t.Run(name, func(t *testing.T) {
			o := Transition(lang.Production, State{Result: lang.Green}, tc.after)

			if o.Next != Final || o.Verdict != tc.want {
				t.Errorf("got %+v, want %+v", o, tc.want)
			}
		})
	}
}
