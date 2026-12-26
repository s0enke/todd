package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// thenTmp is a port whose ReadTree makes then the dir for temp dirs.
type thenTmp struct {
	vcs.VCS
	t    *testing.T
	then string
}

func (v thenTmp) ReadTree(root, tree, dir string) (string, error) {
	v.t.Setenv("TMPDIR", v.then)
	return v.VCS.ReadTree(root, tree, dir)
}

// A base copy that would lack an ignored file is a problem, and no copy is
// left (#1963): a test that needs the file would fail there, which counts as
// red. The problem is of the first file that cannot be copied, here one that
// is not on disk, or of the temp dir.
func TestBaseCopyWithoutAnIgnoredFile(t *testing.T) {
	root, tmp := t.TempDir(), t.TempDir()
	project, _ := vcstest.State{Tracked: []string{"a.toy"}, Ignored: []string{"gone", "lost"}}.Memory(t, root)
	for then, names := range map[string]string{
		tmp:                        "gone",
		filepath.Join(tmp, "none"): filepath.Join(tmp, "none"),
	} {
		t.Setenv("TMPDIR", tmp)

		_, done, problem := baseCopy(thenTmp{project, t, then}, toy.Toy{}, root, "HEAD")

		if !strings.HasPrefix(problem, "todd could not copy the project (") || !strings.Contains(problem, names) {
			t.Errorf("problem %q, want one that names %s", problem, names)
		}
		if done != nil {
			done()
			t.Error("a copy, want none")
		}
		if left, err := os.ReadDir(tmp); len(left) != 0 || err != nil {
			t.Errorf("left in the temp dir: %v, %v; want nothing", left, err)
		}
	}
}
