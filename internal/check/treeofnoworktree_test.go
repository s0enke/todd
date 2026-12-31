package check

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A check of a tree-ish registers no git worktree in the project's repo
// (#978, #1697): the judged test asks git for them while it runs, and git
// names the project's own only.
func TestCheckTreeOfAddsNoGitWorktree(t *testing.T) {
	root := treeOfProject(t, nil)
	tree := treeWith(t, root, map[string]string{
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ] && [ \"$(git -C " + root + " worktree list --porcelain | grep -c '^worktree ')\" = 1 ]\n}\n",
	})

	got := CheckTreeOf(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), root, "HEAD", tree)

	if got.Verdict != "allow" {
		t.Errorf("got %s %q (%s), want allow: one worktree while the tests run", got.Verdict, got.Cause, got.Reason)
	}
}
