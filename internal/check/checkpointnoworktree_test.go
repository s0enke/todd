package check

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A test-only checkpoint judges its tests against the base without a git
// worktree of it (#562): with a git that refuses worktrees, a test added
// that passes is still allowed.
func TestTestOnlyCheckpointNeedsNoWorktree(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_add_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n")
	bin := t.TempDir() // a git that refuses worktrees
	fixture.WriteFile(t, filepath.Join(bin, "git"), "#!/bin/sh\nif [ \"$1\" = worktree ]; then exit 128; fi\nexec "+git+" \"$@\"\n")
	if err := os.Chmod(filepath.Join(bin, "git"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	v := CheckTree(toy.Toy{}, runner.LoadConfig(), root, "HEAD")

	if v.Verdict != "allow" {
		t.Errorf("got %+v, want an allow", v)
	}
}
