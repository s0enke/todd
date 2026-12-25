package base

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A map of the last green that cannot be saved is a problem of the run: a
// reader would go on with the map that is behind (#1197, roborev 4093).
func TestLastGreenMappedSaysTheMapIsNotSaved(t *testing.T) {
	root := lastGreenOf(t, nil)
	path, err := covcache.Path(root, mapFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(path, "in the way"), 0o755); err != nil { // no file can take a directory's place
		t.Fatal(err)
	}

	if problem := LastGreenMapped(git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root); !strings.Contains(problem, "could not save the last green's map") {
		t.Errorf("problem %q, want one that says the map is not saved", problem)
	}
}
