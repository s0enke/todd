package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
)

// A view of the production files leaves out each test file, and each file that
// its caller names (#1596).
func TestTheViewOfTheProductionFilesLeavesOutTestsAndNamedFiles(t *testing.T) {
	view := productionBut(toy.Toy{}, func(path string) bool { return path == "far.toy" })

	for path, want := range map[string]bool{"calc_test.toy": true, "far.toy": true, "calc.toy": false} {
		if got := view.Without(path); got != want {
			t.Errorf("without %s: %v, want %v", path, got, want)
		}
	}
}
