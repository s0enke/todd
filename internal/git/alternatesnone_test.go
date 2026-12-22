package git

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// With no objects shown, command asks git nothing (roborev 2776): every
// check would pay a git process per git call for a state only the Bash
// tree route has.
func TestCommandWithNothingShownAsksGitNothing(t *testing.T) {
	bin, calls := t.TempDir(), filepath.Join(t.TempDir(), "calls")
	fixture.WriteFile(t, filepath.Join(bin, "git"), "#!/bin/sh\necho \"$@\" >>'"+calls+"'\n")
	if err := os.Chmod(filepath.Join(bin, "git"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	_ = command(t.TempDir(), "status")

	if b, err := os.ReadFile(calls); err == nil {
		t.Errorf("command ran git with nothing shown: %s", b)
	}
}
