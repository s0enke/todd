package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// On a tree that isn't green, a removal goes on (#1003): a production edit
// that only deletes, since the last green, may break tests that passed
// before it when each ran a line the removal deleted, or its package's
// tests stop building (they named what it deleted). Anything else that
// breaks a passing test is denied as before.
func TestRemovalOnRed(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"calc", "TestRed"}: false, {"calc", "TestB"}: true, {"calc", "TestA"}: true, {"calc", "TestOk"}: true, {"geo", "TestG"}: true}}
	broken := map[lang.UnitID]bool{{"calc", "TestRed"}: false, {"calc", "TestB"}: false, {"calc", "TestA"}: false, {"calc", "TestOk"}: true}
	ran := map[lang.UnitID]bool{{"calc", "TestA"}: true, {"calc", "TestB"}: true}
	breaks := final(Denied("breaks-passing-test", "this edit breaks TestA, TestB, which passed before it: if intended, change TestA, TestB first so it expects the new behaviour"))
	unbuilt := map[lang.UnitID]bool{{"calc", "TestRed"}: false, {"geo", ""}: false}
	for name, tc := range map[string]struct {
		before, after State
		want          Outcome
	}{
		"broken tests that ran it": {before, State{Result: lang.Red, Units: broken, Deletion: true, RanDeleted: ran},
			final(Verdict{Verdict: "allow", Cause: "removal", After: "red", Reason: "Removal: calc TestA, calc TestB went red. Next: delete exactly these tests, or the lines in them that pin the removed behaviour."})},
		"a broken test that ran none": {before, State{Result: lang.Red, Units: broken, Deletion: true, RanDeleted: map[lang.UnitID]bool{{"calc", "TestA"}: true}}, breaks},
		"more than a deletion":        {before, State{Result: lang.Red, Units: broken, RanDeleted: ran}, breaks},
		"tests that stop building": {State{Result: lang.Red, Units: map[lang.UnitID]bool{{"calc", "TestRed"}: false, {"calc", "TestOk"}: true, {"geo", ""}: false, {"geo", "TestG"}: true}}, State{Result: lang.Amber, Cause: "compile-error", Units: unbuilt, Deletion: true},
			final(Verdict{Verdict: "allow", Cause: "removal", After: "amber/compile-error", Reason: "Removal: geo TestG went red. Next: delete exactly these tests, or the lines in them that pin the removed behaviour."})},
		"a broken test with no result before": {before, State{Result: lang.Red, Units: map[lang.UnitID]bool{{"calc", "TestNew"}: false}, Deletion: true, RanDeleted: map[lang.UnitID]bool{{"calc", "TestNew"}: true}},
			Outcome{Next: RunBeforeFailed}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := Transition(lang.Production, tc.before, tc.after); got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
