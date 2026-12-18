package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Broken code is no red step of each of several touched tests: it may come
// from one of them alone (#1403, roborev 1525). Before the edit or at the
// last green, the edit is test-passes. One touched test's broken code is
// its own when no other test changed.
func TestOwnTestsFailedBrokenCodeOfManyTests(t *testing.T) {
	failed := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", "test_sub"}: false, {"p", "test_add"}: false}}
	broken := State{Result: lang.Amber, Cause: "compile-error"}
	for _, tc := range []struct {
		name                string
		names               []string
		before, atLastGreen State
		gate                bool
	}{
		{"two at the last green", []string{"test_add", "test_sub"}, failed, broken, false},
		{"two before", []string{"test_add", "test_sub"}, broken, failed, false},
		{"one at the last green", []string{"test_sub"}, failed, broken, true},
		{"one before", []string{"test_sub"}, broken, failed, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := OwnTestsFailed(tc.names, tc.before, tc.atLastGreen)
			denied := got.Next == Final && got.Verdict.Verdict == "deny" && got.Verdict.Cause == "test-passes"
			if (got.Next == OverImplementedGate) != tc.gate || denied == tc.gate {
				t.Errorf("got %+v, want gate %v (else deny test-passes)", got, tc.gate)
			}
		})
	}
}
