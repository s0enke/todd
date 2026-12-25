package git

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Files are git's files of root, NUL-separated: the tracked ones and the
// untracked ones git does not ignore (#1664).
func TestFilesAreTrackedAndUntrackedNotIgnored(t *testing.T) {
	root := fixture.Committed(t, map[string]string{".gitignore": "ign\n", "a.txt": "a\n"})
	fixture.WriteFile(t, filepath.Join(root, "b.txt"), "b\n")
	fixture.WriteFile(t, filepath.Join(root, "ign"), "i\n")

	out, err := lsFiles(root)
	if err != nil {
		t.Fatal(err)
	}

	got := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	slices.Sort(got)
	if want := []string{".gitignore", "a.txt", "b.txt"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Outside a repository git fails, and Files says so (#560).
func TestFilesOutsideARepoFail(t *testing.T) {
	if out, err := lsFiles(t.TempDir()); err == nil {
		t.Errorf("got %q and no error, want an error", out)
	}
}
