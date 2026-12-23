package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// The copy holds the shadow's files with their modes and its links as links,
// and leaves out .todd-passone, which holds the copy itself (#1740).
func TestCopyTree(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc/calc.go":          "package calc\n",
		"calc/run.sh":           "#!/bin/sh\n",
		".todd-passone/plan.go": "package main\n",
	})
	if err := os.Chmod(filepath.Join(root, "calc", "run.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("calc.go", filepath.Join(root, "calc", "link.go")); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(root, ".todd-passone", "tree")

	copyTree(root, dst)

	if b, err := os.ReadFile(filepath.Join(dst, "calc", "calc.go")); string(b) != "package calc\n" {
		t.Errorf("calc.go reads %q, %v; want the file", b, err)
	}
	if fi, err := os.Stat(filepath.Join(dst, "calc", "run.sh")); err != nil || fi.Mode().Perm() != 0o755 {
		t.Errorf("run.sh: %v, %v; want mode 0755", fi, err)
	}
	if link, err := os.Readlink(filepath.Join(dst, "calc", "link.go")); link != "calc.go" {
		t.Errorf("link.go links to %q, %v; want calc.go", link, err)
	}
	if _, err := os.Lstat(filepath.Join(dst, ".todd-passone")); !os.IsNotExist(err) {
		t.Errorf("the copy's .todd-passone: %v; want none", err)
	}
}
