package base

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/toddignore"
	"github.com/s0enke/todd/internal/vcs"
)

// treeGhost is a base with a file changed since that it never had and the
// tree hasn't either: leaving it out fails.
type treeGhost struct{}

func (treeGhost) File(_, _ string) ([]byte, error)   { return nil, fs.ErrNotExist }
func (treeGhost) ChangedBy(vcs.VCS, string) []string { return []string{"ghost.go"} }

// A copy of the last green that todd can't build is a problem naming why,
// and no copy (#1033).
func TestTreeFails(t *testing.T) {
	dir, problem := Tree(toddignore.VCS, t.TempDir(), treeGhost{})

	if dir != "" || !strings.Contains(problem, "ghost.go") {
		t.Errorf("got %q, %q; want no copy and a problem naming ghost.go", dir, problem)
	}
}
