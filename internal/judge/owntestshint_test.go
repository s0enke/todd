package judge

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A test-passes deny of the cycle's own tests names the files changed since
// the last green, as the other test-passes deny does (#1246, roborev 1510
// F5): git may have changed one of them.
func TestOwnTestsFailedNamesTheChangedFiles(t *testing.T) {
	failed := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", "test_sub"}: false}}
	changed := []string{"calc.toy", "calc_test.toy"}
	for _, tc := range []struct {
		name        string
		atLastGreen State
	}{
		{"passes at the last green", State{Result: lang.Green, Units: map[lang.UnitID]bool{{"p", "test_sub"}: true}, ChangedSinceLastGreen: changed}},
		{"broken code beside another test", State{Result: lang.Amber, Cause: "compile-error", OtherTestsChanged: true, ChangedSinceLastGreen: changed}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := OwnTestsFailed([]string{"test_sub"}, failed, tc.atLastGreen)
			if !strings.HasSuffix(got.Verdict.Reason, "Changed since the last green (also by git: merge, checkout): calc.toy, calc_test.toy") {
				t.Errorf("got %+v, want the changed files named", got)
			}
		})
	}
}
