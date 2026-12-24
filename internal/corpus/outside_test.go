package corpus

import "testing"

// An outside step is a change no check judged (#1425): it has no verdict,
// and its change is in the tree all the same.
func TestOutsideStepLands(t *testing.T) {
	if !(Step{Kind: "outside"}).Lands() {
		t.Error("Lands() = false, want true")
	}
}
