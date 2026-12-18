package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Broken code at the last green is the touched tests' red step only when no
// other test changed since the last green: a run that builds every test, as
// Go's does, breaks on any of them (#1403, roborev 1510). An assertion
// failure is the touched tests' own either way.
func TestOwnTestsFailedOtherTestsChanged(t *testing.T) {
	failed := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", "test_sub"}: false}}
	for _, tc := range []struct {
		name        string
		atLastGreen State
		gate        bool
	}{
		{"compile-error", State{Result: lang.Amber, Cause: "compile-error", OtherTestsChanged: true}, false},
		{"panic", State{Result: lang.Amber, Cause: "panic", OtherTestsChanged: true}, false},
		{"an assertion", State{Result: lang.Red, Units: failed.Units, OtherTestsChanged: true}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := OwnTestsFailed([]string{"test_sub"}, failed, tc.atLastGreen)
			if (got.Next == OverImplementedGate) != tc.gate {
				t.Errorf("got %+v, want gate %v", got, tc.gate)
			}
		})
	}
}
