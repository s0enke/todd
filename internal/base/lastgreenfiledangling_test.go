package base

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// linkTo makes at, which does not exist, a link to to.
func linkTo(t *testing.T, at, to string) {
	t.Helper()
	if err := os.Remove(at); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(to, at); err != nil {
		t.Fatal(err)
	}
}

// A link at the file whose target is missing is still a link (roborev
// 2131 #1): the copy would write the content through it and make the target.
func TestLastGreenFileGivesNoContentThroughADanglingLink(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"data.txt": "1\n"})
	r := greenAt(root, map[string]string{"data.txt": "2\n"})
	linkTo(t, filepath.Join(root, "data.txt"), filepath.Join(t.TempDir(), "missing"))

	got, err := LastGreenFile(root, r, "data.txt")

	if !errors.Is(err, ErrNoContent) {
		t.Errorf("got %q, %v; want no content", got, err)
	}
}

// A file gone below a link to a directory is reached through the link
// (roborev 2131 #1).
func TestLastGreenFileGivesNoContentOfAFileGoneBelowALink(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"d/x.txt": "1\n"})
	r := greenAt(root, map[string]string{"d/x.txt": "2\n"})
	if err := os.RemoveAll(filepath.Join(root, "d")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "d")); err != nil {
		t.Fatal(err)
	}

	got, err := LastGreenFile(root, r, "d/x.txt")

	if !errors.Is(err, ErrNoContent) {
		t.Errorf("got %q, %v; want no content", got, err)
	}
}
