package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A .toddignore on disk that the judged tree lacks takes no ignored file from
// the judged dir (#1963, roborev 4306): the tree's own list counts there.
func TestCheckTreeOfTakesNoListOfTheDisk(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the map of HEAD is saved in the user's cache
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ] && [ \"$(cat limit.txt)\" = 5 ]\n}\n"
	root := treeOfProject(t, map[string]string{"calc_test.toy": test, ".gitignore": "limit.txt\n"})
	fixture.WriteFile(t, filepath.Join(root, "limit.txt"), "5")
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "add() {\n\techo $(($2 + $1))\n}\n")
	fixture.Git(t, root, "commit", "-qam", "refactor")
	fixture.WriteFile(t, filepath.Join(root, ".toddignore"), "limit.txt\n")

	got := CheckTreeOf(git.Adapter{}, toy.Toy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), root, "HEAD^", "HEAD")

	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (%s), want allow refactor", got.Verdict, got.Cause, got.Reason)
	}
}
