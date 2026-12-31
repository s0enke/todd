package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A production file whose line endings are not what .gitattributes asks for
// is a change in the judged dir, though the tree has the base's blob (#978):
// the weakened test is denied all the same.
func TestCheckTreeOfDeniesAWeakenedTestBesideAFileWithOtherLineEndings(t *testing.T) {
	root := treeOfProject(t, map[string]string{"mul.toy": "# mul\r\nmul() {\n\techo $(($1 * $2))\n}\n"})
	fixture.WriteFile(t, filepath.Join(root, ".gitattributes"), "*.toy text\n")
	fixture.Git(t, root, "add", ".gitattributes")
	fixture.Git(t, root, "commit", "-qm", "attributes")
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), ". ./calc.toy\ntest_add() {\n\tadd 2 3 >/dev/null\n}\n")
	fixture.Git(t, root, "add", "calc_test.toy")
	tree := fixture.Git(t, root, "write-tree")
	if got := fixture.Git(t, root, "diff", "--name-only", "HEAD", tree); got != "calc_test.toy" {
		t.Fatalf("the tree changes %q, want calc_test.toy only", got)
	}

	got := CheckTreeOf(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), root, "HEAD", tree)

	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %s %q (%s), want deny test-weakened", got.Verdict, got.Cause, got.Reason)
	}
}

// A file the project ignores, but the judged tree's own ignore file does not,
// is copied into the judged dir and is a change there (#978): the project's
// .gitignore is not staged, so its untested gen.toy denies the checkpoint.
func TestCheckTreeOfJudgesACopiedFileTheTreeDoesNotIgnore(t *testing.T) {
	root := treeOfProject(t, nil)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "add() {\n\techo $(($2 + $1))\n}\n")
	fixture.Git(t, root, "add", "calc.toy")
	tree := fixture.Git(t, root, "write-tree")
	fixture.WriteFiles(t, root, map[string]string{
		".gitignore": "gen.toy\n",
		"gen.toy":    "gen() {\n\techo untested\n}\n",
	})

	got := CheckTreeOf(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), root, "HEAD", tree)

	if got.Verdict != "deny" || !strings.Contains(got.Reason, "gen.toy") {
		t.Errorf("got %s %q (%s), want a deny that names gen.toy", got.Verdict, got.Cause, got.Reason)
	}
}
