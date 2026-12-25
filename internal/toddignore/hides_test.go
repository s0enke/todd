package toddignore

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A relative root, as `todd check . calc.toy` gives it, has its .toddignore
// read too (#1670).
func TestHidesReadsTheToddignoreOfARelativeRoot(t *testing.T) {
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, ".toddignore"), "calc.toy\n")
	t.Chdir(root)

	if !Hides(vcstest.Memory{T: t, Top: "."}, ".", "calc.toy") {
		t.Error("got not hidden, want hidden")
	}
}

// Hides says root's .toddignore excludes a file, also one that does not
// exist yet (#1085); without a .toddignore it hides none (#1670).
func TestHides(t *testing.T) {
	root := t.TempDir()
	m := vcstest.Memory{T: t, Top: root}
	if Hides(m, root, "newpkg/a.toy") {
		t.Error("without a .toddignore: got hidden, want not hidden")
	}
	fixture.WriteFile(t, filepath.Join(root, ".toddignore"), "newpkg/\n")
	for file, want := range map[string]bool{"newpkg/a.toy": true, "calc.toy": false} {
		if got := Hides(m, root, file); got != want {
			t.Errorf("Hides(%q) = %v, want %v", file, got, want)
		}
	}
}
