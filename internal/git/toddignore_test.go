package git

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// toddignoreHides asks git's own matcher in a fresh empty repo, so only
// .toddignore counts (not .gitignore or tracked files), a negation re-includes,
// and a file that does not exist yet is matched by its patterns (#1085).
func TestToddignoreHides(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		".toddignore": "newpkg/\ngen/*\n!gen/keep.toy\n",
		".gitignore":  "build/\n",
		"calc.toy":    "x=1\n",
	})
	for _, c := range []struct {
		file string
		want bool
	}{
		{"newpkg/a.toy", true},  // hidden, and does not exist yet
		{"gen/x.toy", true},     // hidden by gen/*
		{"gen/keep.toy", false}, // re-included by the negation
		{"build/x.toy", false},  // .gitignore only, not .toddignore
		{"calc.toy", false},     // listed by neither
	} {
		if got := Hides(root, c.file); got != c.want {
			t.Errorf("toddignoreHides(%q) = %v, want %v", c.file, got, c.want)
		}
	}
}

// Without a temp dir toddignoreHides hides nothing rather than touch the repo.
func TestToddignoreHidesNoTempdir(t *testing.T) {
	root := fixture.Committed(t, map[string]string{".toddignore": "newpkg/\n", "calc.toy": "x=1\n"})
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "does-not-exist"))
	if Hides(root, "newpkg/a.toy") {
		t.Error("with no temp dir: got hidden, want not hidden")
	}
}

// toddignoreHides removes the temp repo it makes.
func TestToddignoreHidesCleansUp(t *testing.T) {
	root := fixture.Committed(t, map[string]string{".toddignore": "newpkg/\n", "calc.toy": "x=1\n"})
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	Hides(root, "newpkg/a.toy")
	if entries, _ := os.ReadDir(tmp); len(entries) != 0 {
		t.Errorf("toddignoreHides left %d temp entries behind", len(entries))
	}
}
