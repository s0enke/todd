package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A changed file with a newline in its name, which git's batch can't ask
// for, has the base's content too (roborev 3916).
func TestBaseCopyOfANameWithANewline(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a\nb.toy": "a\n"})
	fixture.WriteFile(t, filepath.Join(root, "a\nb.toy"), "now\n")

	dir, done, problem := baseCopy(git.Adapter{}, toy.Toy{}, root, "HEAD")

	if problem != "" {
		t.Fatalf("problem %q", problem)
	}
	defer done()
	has(t, filepath.Join(dir, "a\nb.toy"), "a\n")
}
