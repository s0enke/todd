package git

import (
	"os"
	"path/filepath"
	"testing"
)

// Excludes says patterns, in .gitignore syntax, exclude a path that need
// not exist: a negation re-includes. It leaves nothing on disk (#1670).
func TestAdapterExcludesByPatterns(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	const patterns = "newpkg/\ngen/*\n!gen/keep.toy\n"
	for name, want := range map[string]bool{
		"newpkg/a.toy": true,
		"gen/x.toy":    true,
		"gen/keep.toy": false,
		"calc.toy":     false,
	} {
		if got := (Adapter{}).Excludes(patterns, name); got != want {
			t.Errorf("Excludes(%q) = %v, want %v", name, got, want)
		}
	}
	if left, _ := os.ReadDir(tmp); len(left) != 0 {
		t.Errorf("%d entries left on disk", len(left))
	}
}

// Without a temp dir there is no answer: nothing is excluded, and nothing
// is written to the working dir.
func TestAdapterExcludesNothingWithoutATempDir(t *testing.T) {
	wd := t.TempDir()
	t.Chdir(wd)
	t.Setenv("TMPDIR", filepath.Join(wd, "does-not-exist"))

	if (Adapter{}).Excludes("newpkg/\n", "newpkg/a.toy") {
		t.Error("got excluded, want not excluded")
	}
	if left, _ := os.ReadDir(wd); len(left) != 0 {
		t.Errorf("%d entries written to the working dir", len(left))
	}
}
