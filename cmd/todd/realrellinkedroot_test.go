package main

import (
	"os"
	"path/filepath"
	"testing"
)

// A root reached through a link gives the same names as the real root, on
// every platform (roborev 2167).
func TestRealRelOfALinkedRoot(t *testing.T) {
	real := t.TempDir()
	if err := os.MkdirAll(filepath.Join(real, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("lib", filepath.Join(real, "d")); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(t.TempDir(), "r")
	if err := os.Symlink(real, root); err != nil {
		t.Fatal(err)
	}

	for file, want := range map[string]string{
		"x/calc.go": "x/calc.go",
		"d/calc.go": "lib/calc.go",
	} {
		if got := realRel(root, filepath.Join(root, file)); got != filepath.FromSlash(want) {
			t.Errorf("realRel(%s) = %q, want %q", file, got, want)
		}
	}
}
