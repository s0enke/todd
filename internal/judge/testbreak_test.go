package judge

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A test edit breaks a passing test outside the dirty tests the way a
// production edit does (Q67, #755): a test of another file that runs a
// changed helper fails after the edit and passed before it. The dirty
// tests' own red is the red step.
func TestTestEditBreaksPassing(t *testing.T) {
	dirty := map[lang.UnitID]bool{{"p", "TestNew"}: true}
	after := func(other bool) State {
		return State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", "TestNew"}: false, {"p", "TestOther"}: other}, Dirty: dirty}
	}
	before := func(other bool) State { return State{Units: map[lang.UnitID]bool{{"p", "TestOther"}: other}} }
	for _, tc := range []struct {
		name          string
		before, after State
		next          Next
		cause         string
	}{
		{"the dirty test red, the other passes", State{}, after(true), Final, "red"},
		{"the other fails, no result before", State{}, after(false), RunBeforeFailed, ""},
		{"the other fails, passed before", before(true), after(false), Final, "breaks-passing-test"},
		{"the other fails, failed before too", before(false), after(false), Final, "red"},
		{"no dirty run told: the red stands", State{}, State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", "TestOther"}: false}}, Final, "red"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.after.Weakened = Allow("red") // the weakened-test check is done (#1338)

			o := Transition(lang.Test, tc.before, tc.after)

			named := tc.cause != "breaks-passing-test" || strings.Contains(o.Verdict.Reason, "TestOther")
			if o.Next != tc.next || o.Verdict.Cause != tc.cause || !named {
				t.Errorf("got %v, want next %v, cause %q (naming TestOther)", o, tc.next, tc.cause)
			}
		})
	}
}
