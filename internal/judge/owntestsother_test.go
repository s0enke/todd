package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A passing unit of a test the edit doesn't touch says nothing about the
// touched tests: they failed before and at the last green (#1403).
func TestOwnTestsFailedIgnoresOtherTests(t *testing.T) {
	s := State{Result: lang.Red, Units: map[lang.UnitID]bool{
		{"p", "test_sub"}: false,
		{"p", "test_add"}: true,
	}}
	if got := OwnTestsFailed([]string{"test_sub"}, s, s); got.Next != OverImplementedGate {
		t.Errorf("got %+v, want the over-implemented gate", got)
	}
}
