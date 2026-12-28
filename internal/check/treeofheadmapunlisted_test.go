package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A checkpoint of the staged tree in which git fails once to list the changes
// leaves the project no map of HEAD: its copy of HEAD can lack the ignored
// files, and the test here reaches no code without one. The map would stay for
// the later checkpoints (#2161).
func TestCheckTreeOfWithoutAListKeepsNoMapOfHead(t *testing.T) {
	step := func(t *testing.T) (root, tree string) {
		t.Setenv("XDG_CACHE_HOME", t.TempDir())
		t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
		root = treeOfProject(t, map[string]string{
			"calc_test.toy": "test_add() {\n\t[ -f limit.txt ] || return 0\n\t. ./calc.toy\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
			".gitignore":    "limit.txt\n",
		})
		fixture.WriteFile(t, filepath.Join(root, "limit.txt"), "5")
		fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "add() {\n\techo $(($1 - $2))\n}\n")
		fixture.Git(t, root, "add", ".")
		return root, fixture.Git(t, root, "write-tree")
	}
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"})
	root, tree := step(t)
	right := CheckTreeOf(git.Adapter{}, toy.Toy{}, c, root, "HEAD", tree)
	if right.Verdict != "deny" || right.Cause != "red" {
		t.Fatalf("with a git that works: got %+v, want deny red", right)
	}
	if _, ok := covcache.LoadHead(root); !ok {
		t.Fatal("with a git that works: no map of HEAD")
	}
	for at := 1; ; at++ {
		root, tree := step(t)
		asked, about := 0, ""
		got := CheckTreeOf(failsAt{git.Adapter{}, at, &asked, &about}, toy.Toy{}, c, root, "HEAD", tree)
		if asked < at {
			break // each list has failed once
		}
		wantWithoutAList(t, at, got, right, about == root)
		if _, ok := covcache.LoadHead(root); ok == (about == root) {
			t.Errorf("list %d failed, about the judged tree: %v; the project got a map of HEAD: %v, want one or the other", at, about == root, ok)
		}
		if again := CheckTreeOf(git.Adapter{}, toy.Toy{}, c, root, "HEAD", tree); again.Verdict != right.Verdict || again.Cause != right.Cause {
			t.Errorf("list %d failed, the same step again: got %s %q, want %s %q", at, again.Verdict, again.Cause, right.Verdict, right.Cause)
		}
	}
}
