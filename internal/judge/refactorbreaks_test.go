package judge

import (
	"cmp"
	"fmt"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A production edit that takes a green tree off green names the units that
// failed after it, sorted, MaxListed of them and how many more (#601), from
// the after state's results; with none failing, its cause. Broken code
// that no test ran, amber/compile-error, is allowed (#643): a refactor may
// pass through it.
func TestRefactorBreaksTestsNamesThem(t *testing.T) {
	failing := func(n int) map[lang.UnitID]bool {
		units := map[lang.UnitID]bool{{"calc", "TestOk"}: true}
		for i := range n {
			units[lang.UnitID{"calc", fmt.Sprintf("Test%02d", i)}] = false
		}
		return units
	}
	tests := func(n int) string {
		var names []string
		for i := range n {
			names = append(names, fmt.Sprintf("calc Test%02d", i))
		}
		return strings.Join(names, ", ")
	}
	for _, tc := range []struct {
		name   string
		after  State
		reason string
		cause  string // refactor-breaks-tests if empty
	}{
		{"two fail", State{Result: lang.Red, Units: map[lang.UnitID]bool{{"calc", "TestB"}: false, {"calc", "TestA"}: false, {"calc", "TestOk"}: true}},
			"after this edit calc TestA, calc TestB fail: a refactor must keep them passing", ""},
		{"as many as listed", State{Result: lang.Red, Units: failing(MaxListed)},
			"after this edit " + tests(MaxListed) + " fail: a refactor must keep them passing", ""},
		{"more than listed", State{Result: lang.Red, Units: failing(MaxListed + 1)},
			"after this edit " + tests(MaxListed) + " and 1 more fail: a refactor must keep them passing", ""},
		{"timeout, no unit", State{Result: lang.Amber, Cause: "timeout"},
			"after this edit the tests are not green (amber/timeout): a refactor must keep them passing", ""},
		{"a package does not build", State{Result: lang.Amber, Cause: "compile-error", Units: map[lang.UnitID]bool{{"calc", ""}: false}},
			"", "amber"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := Transition(lang.Production, State{Result: lang.Green}, tc.after)

			cause := cmp.Or(tc.cause, "refactor-breaks-tests")
			if o.Verdict.Cause != cause || o.Verdict.Reason != tc.reason {
				t.Errorf("got %s: %s\nwant %s: %s", o.Verdict.Cause, o.Verdict.Reason, cause, tc.reason)
			}
		})
	}
}
