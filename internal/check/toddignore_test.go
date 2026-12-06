package check

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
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

			got := Check(toy.Toy{}, runner.LoadConfig(), root, ".toddignore", c.content)

			if got.Verdict != c.verdict || got.Cause != c.cause {
				t.Errorf("got %+v, want %s %s", got, c.verdict, c.cause)
			}
		})
	}
}
