package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The problem of a file of the base under a link that stays names the base
// and the way out of a checkpoint, which has no edit to repeat (roborev
// 3916).
func TestBaseCopyUnderALinkSaysWhatToDo(t *testing.T) {
	root := fixture.Committed(t, map[string]string{".gitignore": "/d\n", "calc.toy": "a\n"})
	fixture.WriteFile(t, filepath.Join(root, "d", "x.toy"), "x\n")
	fixture.Git(t, root, "add", "-f", "d/x.toy")
	fixture.Git(t, root, "commit", "-qm", "x")
	linkTo(t, filepath.Join(root, "d"), t.TempDir())

	_, done, problem := baseCopy(git.Adapter{}, toy.Toy{}, root, "HEAD")

	if want := "todd could not copy the project (d/x.toy is under a link (d), and todd writes nothing through a link): replace d with what HEAD has there, and check again"; problem != want {
		if done != nil {
			done()
		}
		t.Errorf("problem %q; want %q", problem, want)
	}
}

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
