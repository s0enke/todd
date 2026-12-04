package runner

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// brokenError is the error of failingFS's failing read.
type brokenError string

func (e brokenError) Error() string { return string(e) }

const errBroken brokenError = "broken"

// failingFS is fsys with one read failing: fail is "lstat <name>",
// "readlink <name>", "readfile <name>", or "info <name>" for the walk's
// entry of name.
type failingFS struct {
	fs.FS
	fail string
}

func (f failingFS) Lstat(name string) (fs.FileInfo, error) {
	if f.fail == "lstat "+name {
		return nil, errBroken
	}
	return fs.Lstat(f.FS, name)
}

func (f failingFS) ReadLink(name string) (string, error) {
	if f.fail == "readlink "+name {
		return "", errBroken
	}
	return fs.ReadLink(f.FS, name)
}

func (f failingFS) ReadFile(name string) ([]byte, error) {
	if f.fail == "readfile "+name {
		return nil, errBroken
	}
	return fs.ReadFile(f.FS, name)
}

func (f failingFS) ReadDir(name string) ([]fs.DirEntry, error) {
	es, err := fs.ReadDir(f.FS, name)
	for i, e := range es {
		if f.fail == "info "+name+"/"+e.Name() { // fs paths are slash paths
			es[i] = noInfo{e}
		}
	}
	return es, err
}

// noInfo is a walk entry whose file vanished before its Info.
type noInfo struct{ fs.DirEntry }

func (noInfo) Info() (fs.FileInfo, error) { return nil, errBroken }

// A read that fails while copying is the copy's error (#453): the root's
// Lstat, an entry's Info (its file gone after the walk listed it), a
// link's ReadLink, a file's ReadFile. A real tree gives these only in a
// race or to a non-root user; the fake FS gives each one.
func TestCopyFSReadErrors(t *testing.T) {
	t.Parallel()
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "proj"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "proj", "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("a.txt", filepath.Join(src, "proj", "l")); err != nil {
		t.Fatal(err)
	}
	for _, fail := range []string{"lstat proj", "info proj/a.txt", "readlink proj/l", "readfile proj/a.txt"} {
		err := copyFS(failingFS{os.DirFS(src), fail}, "proj", t.TempDir(), nil)

		if !errors.Is(err, errBroken) {
			t.Errorf("%s fails: copyFS = %v, want %v", fail, err, errBroken)
		}
	}
	if err := copyFS(failingFS{os.DirFS(src), ""}, "proj", t.TempDir(), nil); err != nil {
		t.Errorf("nothing fails: copyFS = %v", err)
	}
}

// unlistableFS is fsys whose dirs don't list.
type unlistableFS struct{ fs.FS }

func (unlistableFS) ReadDir(string) ([]fs.DirEntry, error) { return nil, errBroken }

// A dir that doesn't list is the copy's error (#453): the walk hands it to
// the visit, which stops there.
func TestCopyFSUnlistableDir(t *testing.T) {
	t.Parallel()
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "proj"), 0o755); err != nil {
		t.Fatal(err)
	}

	err := copyFS(unlistableFS{os.DirFS(src)}, "proj", t.TempDir(), nil)

	if !errors.Is(err, errBroken) {
		t.Errorf("copyFS = %v, want %v", err, errBroken)
	}
}
