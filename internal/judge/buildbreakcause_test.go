package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A deny whose broken tests no longer build has the cause breaks-build; one
// whose tests build and fail keeps breaks-passing-test, and a mix follows
// the unbuilt package (#1255). Q67's rule is unchanged: only the label is.
func TestBreakCauseByBuild(t *testing.T) {
	for _, tc := range []struct {
		name          string
		before, after map[lang.UnitID]bool
		want          string
	}{
		{"unbuilt", map[lang.UnitID]bool{{"p", ""}: false, {"p", "TestAdd"}: true}, map[lang.UnitID]bool{{"p", ""}: false}, "breaks-build"},
		{"assertion", map[lang.UnitID]bool{{"p", "TestAdd"}: true}, map[lang.UnitID]bool{{"p", "TestAdd"}: false}, "breaks-passing-test"},
		{"mixed", map[lang.UnitID]bool{{"p", ""}: false, {"p", "TestAdd"}: true, {"q", "TestSub"}: true}, map[lang.UnitID]bool{{"p", ""}: false, {"q", "TestSub"}: false}, "breaks-build"},
		{"unbuilt before too", map[lang.UnitID]bool{{"p", ""}: false, {"q", "TestSub"}: true}, map[lang.UnitID]bool{{"p", ""}: false, {"q", "TestSub"}: false}, "breaks-passing-test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := State{Result: lang.Red, Units: tc.before}
			after := State{Result: lang.Red, Units: tc.after}
			if got := Transition(lang.Production, before, after).Verdict.Cause; got != tc.want {
				t.Errorf("cause = %q, want %q", got, tc.want)
			}
		})
	}
}
