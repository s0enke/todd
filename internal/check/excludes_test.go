package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// excludesFile writes patterns to a new exclude file and gives its path.
func excludesFile(t *testing.T, patterns string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "excludes")
	fixture.WriteFile(t, path, patterns)
	return path
}

// Excludes asks git's matcher whether the exclude file excludes file, a
// path that need not exist: a negation re-includes (#1663).
func TestExcludesMatchesTheExcludeFile(t *testing.T) {
	ex := excludesFile(t, "newpkg/\ngen/*\n!gen/keep.toy\n")
	for _, c := range []struct {
		file string
		want bool
	}{
		{"newpkg/a.toy", true},  // under an excluded dir, and does not exist
		{"gen/x.toy", true},     // by gen/*
		{"gen/keep.toy", false}, // re-included by the negation
		{"calc.toy", false},     // matched by no pattern
	} {
		if got := Excludes(ex, c.file); got != c.want {
			t.Errorf("Excludes(%q) = %v, want %v", c.file, got, c.want)
		}
	}
}

// Without a temp dir for its repo Excludes excludes nothing.
func TestExcludesWithoutATempDirExcludesNothing(t *testing.T) {
	ex := excludesFile(t, "newpkg/\n")
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "does-not-exist"))

	if Excludes(ex, "newpkg/a.toy") {
		t.Error("with no temp dir: got excluded, want not excluded")
	}
}

// Excludes removes the temp repo it makes.
func TestExcludesCleansUp(t *testing.T) {
	ex := excludesFile(t, "newpkg/\n")
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)

	Excludes(ex, "newpkg/a.toy")

	if entries, _ := os.ReadDir(tmp); len(entries) != 0 {
		t.Errorf("Excludes left %d temp entries behind", len(entries))
	}
}
