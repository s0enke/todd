package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A base where the project's dir, or one above it, is a link or a file has no
// file of the project (#1963, roborev 4267): its copy is an empty dir with
// the ignored files, and what lies behind the link stays as it is.
func TestBaseCopyWhereTheProjectsDirIsNoDirAtTheBase(t *testing.T) {
	for name, project := range map[string]string{"link": "sub", "link above": "sub/in", "file": "sub"} {
		t.Run(name, func(t *testing.T) {
			top := fixture.Committed(t, map[string]string{".gitignore": "env\n"})
			outside := t.TempDir()
			fixture.WriteFiles(t, outside, map[string]string{"x": "x\n", "in/x": "x\n"})
			at := filepath.Join(top, "sub")
			if name == "file" {
				fixture.WriteFile(t, at, "f\n")
			} else {
				linkTo(t, at, outside)
			}
			fixture.Git(t, top, "add", "sub")
			fixture.Git(t, top, "commit", "-qm", "sub")
			if err := os.Remove(at); err != nil {
				t.Fatal(err)
			}
			root := filepath.Join(top, project)
			fixture.WriteFiles(t, root, map[string]string{".toddignore": "x\n", "x": "now\n", "env": "e\n"})

			dir, done, problem := baseCopy(git.Adapter{}, toy.Toy{}, root, "HEAD")

			if problem != "" {
				t.Fatalf("problem %q", problem)
			}
			defer done()
			for _, f := range []string{"x", "in/x"} {
				has(t, filepath.Join(outside, f), "x\n")
			}
			has(t, filepath.Join(dir, "env"), "e\n")
			if got, err := os.ReadDir(dir); len(got) != 1 || err != nil {
				t.Errorf("the copy holds %v, %v; want env only", got, err)
			}
		})
	}
}
