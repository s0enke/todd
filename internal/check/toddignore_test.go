package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// An edit to .toddignore that makes it newly list a production or test file is
// denied (#1085): since #1082 the base honors .toddignore, so such a file
// would be hidden from the guard. An edit that lists only non-code files, or
// that stops listing a file, stays an allowed other edit.
func TestCheckToddignoreGuard(t *testing.T) {
	for _, c := range []struct {
		name    string
		tree    map[string]string
		content string
		verdict string
		cause   string
	}{
		{"newly lists a production file",
			map[string]string{"calc.toy": "x=1\n"}, "calc.toy\n", "deny", "toddignore-hides-code"},
		{"newly lists a test file",
			map[string]string{"calc.toy": "x=1\n", "calc_test.toy": "t=1\n"}, "calc_test.toy\n", "deny", "toddignore-hides-code"},
		{"lists only a non-code file",
			map[string]string{"calc.toy": "x=1\n", "notes/note.md": "n\n"}, "notes/\n", "allow", "other"},
		{"stops listing a file",
			map[string]string{"calc.toy": "x=1\n", ".toddignore": "calc.toy\n"}, "", "allow", "other"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, c.tree)

			got := Check(base.MapsFor, base.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, ".toddignore", c.content)

			if got.Verdict != c.verdict || got.Cause != c.cause {
				t.Errorf("got %+v, want %s %s", got, c.verdict, c.cause)
			}
		})
	}
}

// An edit to a code file the current .toddignore hides is denied (#1085), even
// one that does not exist yet: the base honors .toddignore since #1082, so the
// guard would otherwise never judge it.
func TestCheckToddignoreHidesCode(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{".toddignore": "newpkg/\n", "calc.toy": "x=1\n"})

	got := Check(base.MapsFor, base.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "newpkg/a.toy", "y=1\n")

	if got.Verdict != "deny" || got.Cause != "toddignore-hides-code" {
		t.Errorf("got %+v, want deny toddignore-hides-code", got)
	}
}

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
		if got := toddignoreHides(root, c.file); got != c.want {
			t.Errorf("toddignoreHides(%q) = %v, want %v", c.file, got, c.want)
		}
	}
}

// Without a temp dir toddignoreHides hides nothing rather than touch the repo.
func TestToddignoreHidesNoTempdir(t *testing.T) {
	root := fixture.Committed(t, map[string]string{".toddignore": "newpkg/\n", "calc.toy": "x=1\n"})
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "does-not-exist"))
	if toddignoreHides(root, "newpkg/a.toy") {
		t.Error("with no temp dir: got hidden, want not hidden")
	}
}

// toddignoreHides removes the temp repo it makes.
func TestToddignoreHidesCleansUp(t *testing.T) {
	root := fixture.Committed(t, map[string]string{".toddignore": "newpkg/\n", "calc.toy": "x=1\n"})
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	toddignoreHides(root, "newpkg/a.toy")
	if entries, _ := os.ReadDir(tmp); len(entries) != 0 {
		t.Errorf("toddignoreHides left %d temp entries behind", len(entries))
	}
}
