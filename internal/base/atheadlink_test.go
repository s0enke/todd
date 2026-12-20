package base

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The record keeps no content of a link (roborev 2113 #1): the copy of the
// last green would write it through the link, into the file it points to.
// A link stays hash-only, as before #1624.
func TestAtHeadKeepsNoContentOfALink(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"data.txt": "1\n"})
	outside := filepath.Join(t.TempDir(), "data.txt")
	if err := os.WriteFile(outside, []byte("2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "data.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "data.txt")); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"data.txt": "2\n"}
	r, _ := Next(toy.Toy{}, Record{}, files, Step{Allowed: true, Green: true, Judged: true})

	r = atHead(root, r, files)

	if _, err := r.File(root, "data.txt"); !errors.Is(err, ErrNoContent) {
		t.Errorf("got %v, want %v", err, ErrNoContent)
	}
}

// Nor of a file under a link to a directory (roborev 2113 #1): git still
// lists d/x, and the copy would write it through d.
func TestAtHeadKeepsNoContentUnderALinkToADirectory(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"d/x": "1\n"})
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "x"), []byte("2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(root, "d")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "d")); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"d/x": "2\n"}
	r, _ := Next(toy.Toy{}, Record{}, files, Step{Allowed: true, Green: true, Judged: true})

	r = atHead(root, r, files)

	if _, err := r.File(root, "d/x"); !errors.Is(err, ErrNoContent) {
		t.Errorf("got %v, want %v", err, ErrNoContent)
	}
}
