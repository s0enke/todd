package runner

import (
	"errors"
	"path/filepath"
	"testing"
)

// WriteFiles writes nothing through a link (#1534): a file that is a link
// becomes a regular file.
func TestWriteFilesReplacesALink(t *testing.T) {
	dir, outside := setDir(t)
	linkAt(t, filepath.Join(dir, "alias"), filepath.Join(outside, "x"))

	if err := WriteFiles(dir, map[string][]byte{"alias": []byte("old\n")}); err != nil {
		t.Fatal(err)
	}

	holds(t, filepath.Join(dir, "alias"), "old\n")
	holds(t, filepath.Join(outside, "x"), "now\n")
}

// A file under a link is an UnderLinkError, and the link's target stays.
func TestWriteFilesUnderALink(t *testing.T) {
	dir, outside := setDir(t)
	linkAt(t, filepath.Join(dir, "d"), outside)

	err := WriteFiles(dir, map[string][]byte{"d/x": []byte("old\n")})

	if !errors.Is(err, UnderLinkError{File: "d/x", Link: "d"}) {
		t.Errorf("got %v; want d/x under the link d", err)
	}
	holds(t, filepath.Join(outside, "x"), "now\n")
}
