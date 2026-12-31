package covermap

import "testing"

// Two trees differ by the files with another hash and the files that only
// one of them has, each counted once.
func TestDiffering(t *testing.T) {
	a := map[string]string{"same.toy": "h1", "changed.toy": "h1", "gone.toy": "h1", "gone2.toy": "h1"}
	b := map[string]string{"same.toy": "h1", "changed.toy": "h2", "new.toy": "h1"}
	if got := Differing(a, b); got != 4 {
		t.Errorf("Differing(a, b) = %d, want 4: one changed, two gone, one new", got)
	}
	if got := Differing(a, a); got != 0 {
		t.Errorf("Differing(a, a) = %d, want 0", got)
	}
}
