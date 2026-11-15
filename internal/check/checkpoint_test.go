package check

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/lang/php"
	"github.com/s0enke/todd/internal/runner"
)

// A checkpoint of a change to tests only judges it in a git worktree of the
// base (Q75), which goes after it with its cache (#383): checkpoint after
// checkpoint, git lists only the project's own worktree and the cache
// holds no more projects. A worktree git cannot add is todd's error; with
// no test changed, no worktree is needed.
func TestCheckTreeTestOnlyChange(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "2m")
	t.Setenv("TODD_EXEC", "")
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	project := func(t *testing.T, changed bool) string {
		root := fixture.Committed(t, map[string]string{
			"go.mod":       "module example.com/calc\n\ngo 1.24\n",
			"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
			"calc_test.go": test,
		})
		if changed {
			fixture.WriteFile(t, filepath.Join(root, "calc_test.go"), strings.Replace(test, "want 5", "Add(2, 3) should be 5", 1))
		}
		return root
	}

	t.Run("cleans up", func(t *testing.T) {
		root := project(t, true)

		first := CheckTree(golang.Go{}, runner.LoadConfig(), root, "HEAD")
		once, _ := os.ReadDir(filepath.Join(cache, "todd"))
		CheckTree(golang.Go{}, runner.LoadConfig(), root, "HEAD")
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
		{"no worktree", true, "deny", "todd-error"},
		{"no worktree, no test changed", false, "allow", "green"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := project(t, c.changed)
			fixture.WriteFile(t, filepath.Join(root, ".git", "worktrees"), "a file: git cannot add a worktree")

			got := CheckTree(golang.Go{}, runner.LoadConfig(), root, "HEAD")

			if got.Verdict != c.verdict || got.Cause != c.cause {
				t.Errorf("got %+v, want %s %s", got, c.verdict, c.cause)
			}
		})
	}
}

// A PHP checkpoint on a tree whose composer.lock differs from the base is
// skipped, before any tool runs: the mounted vendor/ may not match it
// (#287, #383).
func TestPHPCheckpointSkipsChangedLock(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"composer.json": "{}\n", "composer.lock": "{}\n", "src/Calc.php": "<?php\n"})
	fixture.WriteFile(t, filepath.Join(root, "composer.lock"), "{\"packages\": []}\n")

	got := CheckTree(php.New(root), runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=false"}), root, "HEAD")

	if got.Verdict != "allow" || got.Cause != "skipped" || !strings.Contains(got.Reason, "composer.lock") {
		t.Errorf("got %s %q (%s), want allow skipped naming composer.lock", got.Verdict, got.Cause, got.Reason)
	}
}
