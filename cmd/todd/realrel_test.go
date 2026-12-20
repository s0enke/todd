package main

import (
	"os"
	"path/filepath"
	"testing"
)

// realRel is the edited file's name below root by the real path of its
// directory, so an edit through a directory link names the file the link
// leads to (roborev 2140 #3). t.TempDir lies under a link on macOS (/var),
// so each case also has a root that is reached through a link.
func TestRealRel(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("lib", filepath.Join(root, "d")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "out")); err != nil {
		t.Fatal(err)
	}

	for file, want := range map[string]string{
		"d/calc.go":         "lib/calc.go",
		"x/calc.go":         "x/calc.go",
		"calc.go":           "calc.go",
		"d/new/sub/calc.go": "lib/new/sub/calc.go",
		"new/calc.go":       "new/calc.go",
	} {
		if got := realRel(root, filepath.Join(root, file)); got != filepath.FromSlash(want) {
			t.Errorf("realRel(%s) = %q, want %q", file, got, want)
		}
	}
	if got := realRel(root, filepath.Join(root, "out", "calc.go")); filepath.IsLocal(got) {
		t.Errorf("realRel(out/calc.go) = %q, want a name outside root", got)
	}
}
