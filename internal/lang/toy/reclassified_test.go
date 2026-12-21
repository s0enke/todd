package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Toy says which file its testing-helper rule reclassified, as Go does
// (#1684, roborev 2674): a helper's non-test file, not its test file, not a
// file elsewhere.
func TestReclassified(t *testing.T) {
	r, ok := Toy{}.WithTestPackages([]string{"fixture"}).(lang.Reclassified)
	if !ok {
		t.Fatal("toy is no lang.Reclassified")
	}
	for file, want := range map[string]bool{
		"fixture/a.toy":      true,
		"fixture/a_test.toy": false,
		"fixture/notes.txt":  false,
		"calc.toy":           false,
	} {
		if got := r.Reclassified(file); got != want {
			t.Errorf("Reclassified(%q) = %v, want %v", file, got, want)
		}
	}
}
