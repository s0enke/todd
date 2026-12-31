package check

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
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

			got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, ".toddignore", c.content)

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
	root := t.TempDir()
	files := map[string]string{".toddignore": "newpkg/\n", "calc.toy": "x=1\n"}
	fixture.WriteFiles(t, root, files)
	port, _ := vcstest.State{Tracked: []string{".toddignore", "calc.toy"}, Content: files}.Memory(t, root)

	got := Check(runwire.Broker, runwire.Kept, port, toy.Toy{}, runner.LoadConfig(), root, "newpkg/a.toy", "y=1\n")

	if got.Verdict != "deny" || got.Cause != "toddignore-hides-code" {
		t.Errorf("got %+v, want deny toddignore-hides-code", got)
	}
}
