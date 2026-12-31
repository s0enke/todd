package check

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A checkpoint of a change to tests only judges it in a copy of the base
// (Q75, #562), which goes after it with its cache (#383): checkpoint after
// checkpoint, git lists only the project's own worktree and the cache
// holds no more projects. A project where git cannot add a worktree is
// judged all the same; with no test changed, no copy is needed.
func TestCheckTreeTestOnlyChange(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "2m")
	t.Setenv("TODD_EXEC", "")
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	test := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	project := func(t *testing.T, changed bool) string {
		root := fixture.Committed(t, map[string]string{
			"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
			"calc_test.toy": test,
		})
		if changed {
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), strings.Replace(test, "= 5 ]", "-eq 5 ]", 1))
		}
		return root
	}

	t.Run("cleans up", func(t *testing.T) {
		root := project(t, true)

		first := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "HEAD")
		once, _ := os.ReadDir(filepath.Join(cache, "todd"))
		CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "HEAD")
		twice, _ := os.ReadDir(filepath.Join(cache, "todd"))

		out, err := exec.Command("git", "-C", root, "worktree", "list", "--porcelain").Output()
		if n := strings.Count(string(out), "worktree "); err != nil || n != 1 {
			t.Errorf("git lists %d worktrees (%v), want 1:\n%s", n, err, out)
		}
		if len(twice) != len(once) {
			t.Errorf("the cache holds %d projects after the second checkpoint, %d after the first", len(twice), len(once))
		}
		if first.Verdict != "allow" || first.Cause != "refactor" {
			t.Errorf("got %+v, want allow refactor", first)
		}
	})
	for _, c := range []struct {
		name           string
		changed        bool
		verdict, cause string
	}{
		{"no worktree", true, "allow", "refactor"}, // the base is a copy, not a worktree (#562)
		{"no worktree, no test changed", false, "allow", "green"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := project(t, c.changed)
			fixture.WriteFile(t, filepath.Join(root, ".git", "worktrees"), "a file: git cannot add a worktree")

			got := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "HEAD")

			if got.Verdict != c.verdict || got.Cause != c.cause {
				t.Errorf("got %+v, want %s %s", got, c.verdict, c.cause)
			}
		})
	}
}
