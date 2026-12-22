package base

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// replaceByLink makes at a link to to.
func replaceByLink(t *testing.T, at, to string) {
	t.Helper()
	if err := os.RemoveAll(at); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(to, at); err != nil {
		t.Fatal(err)
	}
}

// greenAt is the record of files, at root's HEAD.
func greenAt(root string, files map[string]string) Record {
	r, _ := Next(toy.Toy{}, Record{}, files, Step{Allowed: true, Green: true, Judged: true})
	return atHead(git.Adapter{}, root, r, files)
}

// The record marks the content atHead keeps, which is of no code: the check
// for a link reads it, and the reader needs no classifier.
func TestAtHeadMarksTheContentItKeeps(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"data.txt": "1\n"})

	r := greenAt(root, map[string]string{"data.txt": "2\n", "calc.toy": "code\n"})

	if !slices.Equal(r.OffHead, []string{hash("2\n")}) {
		t.Errorf("got %v; want data.txt's content marked, and not calc.toy's", r.OffHead)
	}
}

// A file that is no code and is reached through a link now has no content
// of the record's (roborev 2122 #1): the copy would write it through the
// link. The file the link points to keeps it.
func TestLastGreenFileGivesNoContentThroughALink(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"data.txt": "1\n"})
	fixture.WriteFile(t, filepath.Join(root, "data.txt"), "2\n")
	replaceByLink(t, filepath.Join(root, "alias.txt"), filepath.Join(root, "data.txt"))
	r := greenAt(root, map[string]string{"data.txt": "2\n", "alias.txt": "2\n"})
	fixture.WriteFile(t, filepath.Join(root, "data.txt"), "3\n")

	alias, aerr := LastGreenFile(root, r, "alias.txt")
	data, derr := LastGreenFile(root, r, "data.txt")

	if !errors.Is(aerr, ErrNoContent) || string(data) != "2\n" || derr != nil {
		t.Errorf("got alias %q, %v, data %q, %v; want no content, and data's 2", alias, aerr, data, derr)
	}
}

// Nor when the file became a link after the green (roborev 2122 #2).
func TestLastGreenFileGivesNoContentOfALinkMadeAfterTheGreen(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"data.txt": "1\n"})
	fixture.WriteFile(t, filepath.Join(root, "data.txt"), "2\n")
	r := greenAt(root, map[string]string{"data.txt": "2\n"})
	outside := filepath.Join(t.TempDir(), "out.txt")
	fixture.WriteFile(t, outside, "3\n")
	replaceByLink(t, filepath.Join(root, "data.txt"), outside)

	b, err := LastGreenFile(root, r, "data.txt")

	if !errors.Is(err, ErrNoContent) {
		t.Errorf("got %q, %v; want %v", b, err, ErrNoContent)
	}
}

// Nor of a file under a link to a directory: git lists d/x, and the copy
// would write it through d.
func TestLastGreenFileGivesNoContentUnderALinkToADirectory(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"d/x": "1\n"})
	fixture.WriteFile(t, filepath.Join(root, "d", "x"), "2\n")
	r := greenAt(root, map[string]string{"d/x": "2\n"})
	outside := t.TempDir()
	fixture.WriteFile(t, filepath.Join(outside, "x"), "3\n")
	replaceByLink(t, filepath.Join(root, "d"), outside)

	b, err := LastGreenFile(root, r, "d/x")

	if !errors.Is(err, ErrNoContent) {
		t.Errorf("got %q, %v; want %v", b, err, ErrNoContent)
	}
}

// A file that was a link at the green and is a regular file now keeps the
// green's content (roborev 2122 #3): only the tree of now can write
// through a link.
func TestLastGreenFileKeepsTheContentOfALinkThatIsGone(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"flag": "1\n"})
	outside := filepath.Join(t.TempDir(), "flag")
	fixture.WriteFile(t, outside, "on\n")
	replaceByLink(t, filepath.Join(root, "flag"), outside)
	r := greenAt(root, map[string]string{"flag": "on\n"})
	if err := os.Remove(filepath.Join(root, "flag")); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "flag"), "off\n")

	b, err := LastGreenFile(root, r, "flag")

	if string(b) != "on\n" || err != nil {
		t.Errorf("got %q, %v; want the green's on", b, err)
	}
}

// A code file through a link is as on main: the record's content (#1534
// owns the writes through it).
func TestLastGreenFileGivesACodeFileThroughALink(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "head\n"})
	outside := filepath.Join(t.TempDir(), "calc.toy")
	fixture.WriteFile(t, outside, "green\n")
	replaceByLink(t, filepath.Join(root, "calc.toy"), outside)
	r := greenAt(root, map[string]string{"calc.toy": "green\n"})
	fixture.WriteFile(t, outside, "now\n")

	b, err := LastGreenFile(root, r, "calc.toy")

	if string(b) != "green\n" || err != nil {
		t.Errorf("got %q, %v; want the record's green", b, err)
	}
}
