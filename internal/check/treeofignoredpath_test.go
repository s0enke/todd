package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A file of the judged tree stays as the tree has it where the project has an
// ignored file at its path (#1963): the index no longer has limit.txt, so git
// names the disk's as ignored, and the test reads the tree's.
func TestCheckTreeOfKeepsTheTreesFileOverAnIgnoredOne(t *testing.T) {
	root := treeOfProject(t, map[string]string{
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = \"$(cat limit.txt)\" ]\n}\n",
		"limit.txt":     "5\n",
	})
	fixture.WriteFile(t, filepath.Join(root, ".gitignore"), "limit.txt\n")
	fixture.Git(t, root, "rm", "-q", "--cached", "limit.txt")
	fixture.WriteFile(t, filepath.Join(root, "limit.txt"), "6\n")

	got := CheckTreeOf(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), root, "HEAD", "HEAD^{tree}")

	if got.Verdict != "allow" || got.Cause != "green" {
		t.Errorf("got %s %q (%s), want allow green", got.Verdict, got.Cause, got.Reason)
	}
}
