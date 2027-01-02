package judge

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// On a red tree a breaks-build deny says to fix the failing test first: from
// green an edit may pass through broken code (#1703).
func TestBreaksBuildOnRedSaysFixTheFailingTestFirst(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", ""}: false, {"p", "TestA"}: true, {"p", "TestB"}: false}}
	after := State{Result: lang.Amber, Cause: "compile-error", Units: map[lang.UnitID]bool{{"p", ""}: false}}

	v := Transition(lang.Production, before, after).Verdict

	want := "; or fix the failing test first: on a green tree an edit may pass through broken code"
	if v.Cause != "breaks-build" || !strings.HasSuffix(v.Reason, want) {
		t.Errorf("got %s: %s\nwant breaks-build, ending %q", v.Cause, v.Reason, want)
	}
}

// On an amber tree no test is known to be the one to fix, so the deny does not
// say it.
func TestBreaksBuildOnAmberNamesNoFailingTest(t *testing.T) {
	before := State{Result: lang.Amber, Cause: "panic", Units: map[lang.UnitID]bool{{"p", ""}: false, {"p", "TestA"}: true, {"p", "TestB"}: false}}
	after := State{Result: lang.Amber, Cause: "compile-error", Units: map[lang.UnitID]bool{{"p", ""}: false}}

	v := Transition(lang.Production, before, after).Verdict

	if v.Cause != "breaks-build" || strings.Contains(v.Reason, "fix the failing test first") {
		t.Errorf("got %s: %s\nwant breaks-build without the failing test", v.Cause, v.Reason)
	}
}
