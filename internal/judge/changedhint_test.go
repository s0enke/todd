package judge

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// An amber-passes deny names the files changed since the last green (#1247):
// one git changed (a merge, a checkout) makes the tests differ from the last
// green's although the cycle did not touch them.
func TestAmberPassesNamesChangedSinceLastGreen(t *testing.T) {
	before := State{Result: lang.Amber, Cause: "compile-error"}
	after := State{Result: lang.Green, ChangedSinceLastGreen: []string{"internal/cycle/cycle.go", "internal/lang/unitid_test.go"}}

	o := Transition(lang.Production, before, after)

	want := ". Changed since the last green (also by git: merge, checkout): internal/cycle/cycle.go, internal/lang/unitid_test.go"
	if o.Verdict.Cause != "amber-passes" || !strings.HasSuffix(o.Verdict.Reason, want) {
		t.Errorf("got %+v, want amber-passes ending %q", o.Verdict, want)
	}
}
