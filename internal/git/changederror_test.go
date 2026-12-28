package git

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A failed list of the changes is an error with git's own message, and the
// untracked names still come (#2161).
func TestChangedGivesGitsMessage(t *testing.T) {
	names, err := Adapter{}.Changed(changedNamesRepo(t), "nope")

	if err == nil || !strings.Contains(err.Error(), "fatal: ") {
		t.Errorf("error %v; want git's message", err)
	}
	if want := []string{"c.txt"}; !slices.Equal(names, want) {
		t.Errorf("got %q; want %q", names, want)
	}
}

// A list that git gives is no error (#2161).
func TestChangedWithoutAFailure(t *testing.T) {
	names, err := Adapter{}.Changed(filepath.Join(changedNamesRepo(t), "sub"), "HEAD")

	if want := []string{"b.txt"}; err != nil || !slices.Equal(names, want) {
		t.Errorf("got %q, %v; want %q", names, err, want)
	}
}

// A failed list of the changes in a dir is an error with git's own message,
// or with the system's when todd has no temp dir for the index (#2161).
func TestChangedInGivesTheMessage(t *testing.T) {
	root, tree, dir := judged(t)

	if names, err := (Adapter{}).ChangedIn(root, "nope", tree, dir); err == nil || names != nil || !strings.Contains(err.Error(), "fatal: ") {
		t.Errorf("an unknown base: %q, %v; want git's message", names, err)
	}
	if names, err := (Adapter{}).ChangedIn(filepath.Join(root, "sub"), "HEAD", tree, filepath.Join(dir, "sub")); err != nil || !slices.Equal(names, []string{"b.txt", "gen.txt"}) {
		t.Errorf("a known base: %q, %v; want b.txt and gen.txt", names, err)
	}
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "gone"))
	if names, err := (Adapter{}).ChangedIn(root, "HEAD", tree, dir); err == nil || names != nil {
		t.Errorf("no temp dir: %q, %v; want an error", names, err)
	}
}
