package base

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A map of the last green that cannot be saved is a problem of the run: a
// reader would go on with the map that is behind (#1197, roborev 4093).
func TestLastGreenMappedSaysTheMapIsNotSaved(t *testing.T) {
	root, repo := lastGreenIn(t, nil)
	fillKept(t)

	if problem := LastGreenMapped(runner.Kept, repo, toy.Toy{}, runner.LoadConfig(), root); !strings.Contains(problem, "could not save the last green's map") {
		t.Errorf("problem %q, want one that says the map is not saved", problem)
	}
}
