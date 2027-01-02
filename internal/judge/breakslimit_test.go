package judge

import (
	"fmt"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A deny for broken tests names the first MaxListed of them, sorted, and how
// many more (#1641), at each place it names them. The packages whose tests do
// not build are all named.
func TestBreaksPassingLimitsNames(t *testing.T) {
	const broken = MaxListed + 2
	passed := map[lang.UnitID]bool{}
	failed := map[lang.UnitID]bool{}
	unbuilt := map[lang.UnitID]bool{}
	var tests, pkgs []string
	for i := range broken {
		pkg, test := fmt.Sprintf("p%02d", i), fmt.Sprintf("Test%02d", i)
		passed[lang.UnitID{pkg, ""}] = false
		passed[lang.UnitID{pkg, test}] = true
		failed[lang.UnitID{pkg, test}] = false
		unbuilt[lang.UnitID{pkg, ""}] = false
		tests = append(tests, test)
		pkgs = append(pkgs, pkg)
	}
	names := strings.Join(tests[:MaxListed], ", ") + " and 2 more"

	for _, tc := range []struct {
		cause  string
		after  map[lang.UnitID]bool
		reason string
	}{
		{"breaks-passing-test", failed,
			"this edit breaks " + names + ", which passed before it: if intended, change " + names + " first so it expects the new behaviour"},
		{"breaks-build", unbuilt,
			"this edit stops the tests of " + strings.Join(pkgs, ", ") + " from building, and " + names + " passed before it: order the edits so each one compiles (e.g. add the method to every type before the interface), or use a refactoring tool (gopls, rf) for moves and renames; or fix the failing test first: on a green tree an edit may pass through broken code"},
	} {
		t.Run(tc.cause, func(t *testing.T) {
			before := State{Result: lang.Red, Units: passed}
			after := State{Result: lang.Red, Units: tc.after}
			v := Transition(lang.Production, before, after).Verdict
			if v.Cause != tc.cause || v.Reason != tc.reason {
				t.Errorf("got %s: %s\nwant %s: %s", v.Cause, v.Reason, tc.cause, tc.reason)
			}
		})
	}
}
