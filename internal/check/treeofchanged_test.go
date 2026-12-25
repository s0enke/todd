package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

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

	got := CheckTreeOf(git.Adapter{}, toy.Toy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), root, "HEAD", tree)

	if got.Verdict != "deny" || !strings.Contains(got.Reason, "gen.toy") {
		t.Errorf("got %s %q (%s), want a deny that names gen.toy", got.Verdict, got.Cause, got.Reason)
	}
}
