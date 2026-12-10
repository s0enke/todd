package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A removal on red with a failed unit that has no result before asks for
// RunBeforeFailed before any removal allow (#1003, #418): it may have passed.
func TestRemovalOnRedReranUnknown(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"calc", "TestA"}: true}}
	after := State{Result: lang.Red, Deletion: true,
		Units:      map[lang.UnitID]bool{{"calc", "TestA"}: false, {"calc", "TestNew"}: false},
		RanDeleted: map[lang.UnitID]bool{{"calc", "TestA"}: true}}

	o := Transition(lang.Production, before, after)

	if o.Next != RunBeforeFailed {
		t.Errorf("got next %v, verdict %+v; want RunBeforeFailed", o.Next, o.Verdict)
	}
}

// A known unit that broke without running a deleted line denies a removal
// on red before any rerun, whatever the order of the units (#418).
func TestRemovalOnRedDeniesKnownBeforeUnknown(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"calc", "TestB"}: true}}
	after := State{Result: lang.Red, Deletion: true,
		Units: map[lang.UnitID]bool{{"calc", "TestA"}: false, {"calc", "TestB"}: false}}

	o := Transition(lang.Production, before, after)

	if o.Next != Final || o.Verdict.Cause != "breaks-passing-test" {
		t.Errorf("got next %v, cause %q; want a breaks-passing-test deny", o.Next, o.Verdict.Cause)
	}
}
