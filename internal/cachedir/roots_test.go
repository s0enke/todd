package cachedir

import (
	"os"
	"testing"
)

// Drop deletes the cache of the project at root, and no other's (#383).
func TestDropLeavesTheOtherProjects(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	root, other := t.TempDir(), t.TempDir()
	for _, r := range []string{root, other} {
		if err := Write(r, "x.json", 1); err != nil {
			t.Fatal(err)
		}
	}

	Drop(root)

	_, dropped := Read[int](root, "x.json")
	_, kept := Read[int](other, "x.json")
	if dropped || !kept {
		t.Errorf("the dropped project's file there %v, the other's %v; want only the other's", dropped, kept)
	}
}

// A relative root is the project it names from the working dir: "." in two
// projects is two caches (#306).
func TestARelativeRootIsOfTheWorkingDir(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	a, b := t.TempDir(), t.TempDir()
	t.Chdir(a)
	if err := Write(".", "x.json", 1); err != nil {
		t.Fatal(err)
	}

	_, own := Read[int](a, "x.json")
	t.Chdir(b)
	_, other := Read[int](".", "x.json")

	if !own || other {
		t.Errorf("the absolute root sees the file %v, another project's %q %v; want only the absolute root", own, ".", other)
	}
}

// Without a user cache dir there is no place for a file: a write fails and
// leaves the project alone, and a read finds nothing.
func TestWithoutACacheDir(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", "")
	dir := t.TempDir()
	t.Chdir(dir)

	err := Write(".", "x.json", 1)

	_, ok := Read[int](".", "x.json")
	if left, _ := os.ReadDir(dir); err == nil || ok || len(left) != 0 {
		t.Errorf("err %v, read %v, files in the project %v; want an error, no read and no file", err, ok, left)
	}
}

// A file that reads only in part is no file: no part of it comes back.
func TestReadGivesNoPartOfABrokenFile(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	root := t.TempDir()
	if err := Write(root, "x.json", []any{1, "no number"}); err != nil {
		t.Fatal(err)
	}

	if got, ok := Read[[]int](root, "x.json"); ok || got != nil {
		t.Errorf("got %v (ok %v), want nothing", got, ok)
	}
}
