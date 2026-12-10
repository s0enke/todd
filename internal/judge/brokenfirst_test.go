package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A unit known to be broken denies at once, before any rerun of the units
// with no result before (Q67, #418): the verdict needs no more than one.
func TestBreaksPassingDeniesKnownBrokenBeforeUnknown(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", "TestA"}: true}}
	after := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", "TestA"}: false, {"q", "TestB"}: false}}

	o := Transition(lang.Production, before, after)

	if o.Next != Final || o.Verdict.Cause != "breaks-passing-test" {
		t.Errorf("got next %v, cause %q; want a breaks-passing-test deny without RunBeforeFailed", o.Next, o.Verdict.Cause)
	}
}
