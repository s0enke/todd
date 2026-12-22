package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
)

// An edit that puts the rest back to the last green is back, also when the
// file still differs from the last green byte for byte: a test added this
// cycle stays untouched (#1572). TestBackTo's "puts the rest back" ends
// byte for byte at the last green and so never reaches the rest.
func TestBackToPutsTheRestBackBesideATestOfThisCycle(t *testing.T) {
	const (
		a      = "test_a() {\nassert 1\n}\n"
		b      = "test_b() {\nassert 3\n}\n"
		marked = "x = 1\n"
	)
	if !BackTo(toy.Toy{}, []byte(a), []byte(marked+a+b), []byte(a+b)) {
		t.Error("BackTo = false, want true: the rest is the last green's again and test_b is untouched")
	}
}
