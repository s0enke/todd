package base

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A file that is no code, changed since the last green, stays in the last
// green's copy as it is on disk: the record holds no content of it, and
// the last green had it, and HEAD has another (#1589). A file new since is
// still left out.
func TestTreeKeepsAChangedFileThatIsNoCode(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root, m := vcstest.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "a.txt": "0\n"})
	r, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "a.txt": "1\n"}, Step{Allowed: true, Green: true, Judged: true})
	fixture.WriteFile(t, filepath.Join(root, "a.txt"), "2\n")
	fixture.WriteFile(t, filepath.Join(root, "new.txt"), "new\n")
	m.Paths = append(m.Paths, "new.txt")

	dir, problem := Tree(m, root, r)

	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	a, err := os.ReadFile(filepath.Join(dir, "a.txt"))
	if _, gone := os.Stat(filepath.Join(dir, "new.txt")); problem != "" || err != nil || string(a) != "2\n" || gone == nil {
		t.Errorf("got a.txt %q (%v), new.txt there: %v, problem %q; want a.txt as on disk and no new.txt", a, err, gone == nil, problem)
	}
}
