package git

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Ignored are the untracked paths git ignores under root: a dir
// ignored as a whole is one entry with a trailing slash, an ignored file
// is its own entry; tracked and unignored files are not in it (#1663).
func TestIgnoredPathsAreTheIgnoredFilesAndDirs(t *testing.T) {
	root := fixture.Committed(t, map[string]string{".gitignore": "gen/\nlimit.txt\n", "a.txt": "a\n"})
	fixture.WriteFile(t, filepath.Join(root, "gen", "y"), "y")
	fixture.WriteFile(t, filepath.Join(root, "limit.txt"), "5")
	fixture.WriteFile(t, filepath.Join(root, "b.txt"), "b")

	got := (Adapter{}).Ignored(root)

	slices.Sort(got)
	if want := []string{"gen/", "limit.txt"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Outside a repository git fails: no paths.
func TestIgnoredPathsOutsideARepoAreNone(t *testing.T) {
	if got := (Adapter{}).Ignored(t.TempDir()); len(got) != 0 {
		t.Errorf("got %q, want none", got)
	}
}
