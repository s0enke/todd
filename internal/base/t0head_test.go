package base

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// T0, the tree of the first check, names HEAD's commit and keeps the
// content of a file that is no code whose blob at HEAD is another, as a
// record does (#1624): HEAD may move before the copy of T0 needs it.
func TestOfKeepsTheContentHeadDoesNotHave(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	root := fixture.Committed(t, map[string]string{"data.txt": "1\n"})
	fixture.WriteFile(t, filepath.Join(root, "data.txt"), "2\n")

	t0 := Of(git.Adapter{}, toy.Toy{}, root)

	r, _ := t0.(Record)
	b, err := r.FileBy(cycle.VCS, root, "data.txt")
	if head := fixture.Git(t, root, "rev-parse", "HEAD"); err != nil || string(b) != "2\n" || r.Head != head {
		t.Errorf("got %q (%v), Head %q; want the first check's 2, Head %q", b, err, r.Head, head)
	}
}
