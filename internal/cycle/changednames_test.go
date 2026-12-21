package cycle

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// changedNamesRepo is a repo with a.txt changed, sub/b.txt changed, c.txt
// new and ign new but ignored.
func changedNamesRepo(t *testing.T) string {
	t.Helper()
	root := fixture.Committed(t, map[string]string{".gitignore": "ign\n", "a.txt": "a\n", "sub/b.txt": "b\n"})
	fixture.WriteFiles(t, root, map[string]string{"a.txt": "a2\n", "sub/b.txt": "b2\n", "c.txt": "c\n", "ign": "i\n"})
	return root
}

// changedNames are git's changed files against rev and the untracked ones
// it does not ignore (#1664).
func TestChangedNamesAreDiffAndUntracked(t *testing.T) {
	names, ok := changedNames(changedNamesRepo(t), "HEAD")

	slices.Sort(names)
	if want := []string{"a.txt", "c.txt", "sub/b.txt"}; !ok || !slices.Equal(names, want) {
		t.Errorf("got %q, %v; want %q, true", names, ok, want)
	}
}

// The diff options go to git's diff: --relative in a subdir names only the
// subdir's files, relative to it (#1664).
func TestChangedNamesPassTheDiffOptions(t *testing.T) {
	names, ok := changedNames(filepath.Join(changedNamesRepo(t), "sub"), "HEAD", "--relative")

	if want := []string{"b.txt"}; !ok || !slices.Equal(names, want) {
		t.Errorf("got %q, %v; want %q, true", names, ok, want)
	}
}

// A rev git does not know fails the diff: not ok, and the untracked names
// still come (#1664).
func TestChangedNamesWithAnUnknownRev(t *testing.T) {
	names, ok := changedNames(changedNamesRepo(t), "nope")

	if want := []string{"c.txt"}; ok || !slices.Equal(names, want) {
		t.Errorf("got %q, %v; want %q, false", names, ok, want)
	}
}
