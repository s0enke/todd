package runner

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// setDir is a directory to set files in and one outside it, which holds x.
func setDir(t *testing.T) (dir, outside string) {
	t.Helper()
	dir, outside = t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "x"), []byte("now\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, outside
}

// holds fails t unless path is a regular file with content.
func holds(t *testing.T, path, content string) {
	t.Helper()
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() {
		t.Errorf("%s: %v, %v; want a regular file", path, fi, err)
		return
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != content {
		t.Errorf("%s = %q, %v; want %q", path, b, err, content)
	}
}

// A file that is a link is set as a regular file with the mode asked for,
// and the link's target keeps its content (#1534).
func TestSetFilesReplacesALink(t *testing.T) {
	dir, outside := setDir(t)
	linkAt(t, filepath.Join(dir, "alias"), filepath.Join(outside, "x"))

	if err := SetFiles(dir, map[string]string{"alias": "old\n"}, 0o700); err != nil {
		t.Fatal(err)
	}

	holds(t, filepath.Join(dir, "alias"), "old\n")
	holds(t, filepath.Join(outside, "x"), "now\n")
	if fi, err := os.Stat(filepath.Join(dir, "alias")); err != nil || fi.Mode().Perm() != 0o700 {
		t.Errorf("alias: %v, %v; want mode 0700", fi, err)
	}
}

// A file under a link that files removes is set in a directory of its own:
// the link goes first. A link behind the removed one does not count.
func TestSetFilesUnderALinkItRemoves(t *testing.T) {
	dir, outside := setDir(t)
	linkAt(t, filepath.Join(dir, "d"), outside)
	linkAt(t, filepath.Join(outside, "e"), t.TempDir())

	if err := SetFiles(dir, map[string]string{"d": Removed, "d/x": "old\n", "d/e/y": "y\n"}, 0o644); err != nil {
		t.Fatal(err)
	}

	holds(t, filepath.Join(dir, "d", "x"), "old\n")
	holds(t, filepath.Join(dir, "d", "e", "y"), "y\n")
	holds(t, filepath.Join(outside, "x"), "now\n")
}

// A file under a link that stays is an UnderLinkError, before any change,
// for a removal as for a write. It names the file, the link and a way out.
func TestSetFilesUnderALinkThatStays(t *testing.T) {
	for _, content := range []string{Removed, "old\n"} {
		dir, outside := setDir(t)
		linkAt(t, filepath.Join(dir, "d"), outside)

		err := SetFiles(dir, map[string]string{"a": "a\n", "d/x": content}, 0o644)

		var under UnderLinkError
		if !errors.As(err, &under) || under != (UnderLinkError{File: "d/x", Link: "d"}) {
			t.Fatalf("got %v; want d/x under the link d", err)
		}
		if msg := err.Error(); !strings.Contains(msg, "d/x is under a link (d)") || !strings.Contains(msg, "Replace d with a file or directory") {
			t.Errorf("got %q; want the file, the link and a way out", msg)
		}
		if _, err := os.Lstat(filepath.Join(dir, "a")); !os.IsNotExist(err) {
			t.Errorf("a: %v; want nothing set", err)
		}
		holds(t, filepath.Join(outside, "x"), "now\n")
	}
}

// A file that can't be set is the error, the first one if there are more,
// and the files after it are set.
func TestSetFilesSetsTheRestAfterAFailure(t *testing.T) {
	dir, _ := setDir(t)
	for _, d := range []string{"a", "b"} {
		if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	err := SetFiles(dir, map[string]string{"a": "a\n", "b": "b\n", "c": "c\n"}, 0o644)

	var failed *os.PathError
	if !errors.As(err, &failed) || failed.Path != filepath.Join(dir, "a") {
		t.Errorf("got %v; want a's error", err)
	}
	holds(t, filepath.Join(dir, "c"), "c\n")
}
