package base

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// treeGhost is a base with a file changed since that it never had, and that
// is a directory with content in the tree: leaving it out fails.
type treeGhost struct{}

func (treeGhost) File(_, _ string) ([]byte, error)               { return nil, fs.ErrNotExist }
func (treeGhost) FileBy(vcs.VCS, string, string) ([]byte, error) { return nil, fs.ErrNotExist }
func (treeGhost) ChangedBy(vcs.VCS, string) []string             { return []string{"ghost.go"} }

// A copy of the last green that todd can't build is a problem naming why,
// and no copy (#1033).
func TestTreeFails(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "ghost.go", "sub"), 0o755); err != nil {
		t.Fatal(err)
	}

	dir, problem := Tree(git.Adapter{}, root, treeGhost{})

	if dir != "" || !strings.Contains(problem, "ghost.go") {
		t.Errorf("got %q, %q; want no copy and a problem naming ghost.go", dir, problem)
	}
}
