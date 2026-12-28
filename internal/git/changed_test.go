package git

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Changed names root's changed and new files, relative to root; a staged
// rename is both names (#1669).
func TestChangedNamesRootsFilesAndBothNamesOfARename(t *testing.T) {
	root := changedNamesRepo(t)
	fixture.Git(t, root, "mv", "sub/b.txt", "sub/moved.txt")

	names, err := Adapter{}.Changed(filepath.Join(root, "sub"), "HEAD")

	slices.Sort(names)
	if want := []string{"b.txt", "moved.txt"}; err != nil || !slices.Equal(names, want) {
		t.Errorf("got %q, %v; want %q", names, err, want)
	}
}

// ChangedInRepo names the changed files of the whole repo, from its top,
// for a root below it; a staged rename is its new name only (#1669).
func TestChangedInRepoNamesTheWholeRepoAndARenameOnce(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n", "sub/b.txt": "b\n"})
	fixture.WriteFile(t, filepath.Join(root, "a.txt"), "a2\n")
	fixture.Git(t, root, "mv", "sub/b.txt", "sub/moved.txt")

	names, ok := Adapter{}.ChangedInRepo(filepath.Join(root, "sub"), "HEAD")

	slices.Sort(names)
	if want := []string{"a.txt", "sub/moved.txt"}; !ok || !slices.Equal(names, want) {
		t.Errorf("got %q, %v; want %q, true", names, ok, want)
	}
}
