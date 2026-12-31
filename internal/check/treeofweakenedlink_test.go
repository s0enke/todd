package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A weakened test of a judged tree is judged on the base as git writes it
// (#1963): cfg is a link there and a regular file in the tree. In a base with
// the link's text as a file the test fails, which passes for a red step.
func TestCheckTreeOfDeniesAWeakenedTestOnTheBasesLinks(t *testing.T) {
	reads := " [ \"$(cat cfg)\" = a ]\n}\n"
	root := treeOfProject(t, map[string]string{
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ] &&" + reads,
		"cfg.a":         "a\n",
	})
	cfg := filepath.Join(root, "cfg")
	linkTo(t, cfg, "cfg.a")
	fixture.Git(t, root, "add", "cfg")
	fixture.Git(t, root, "commit", "-qm", "link")
	if err := os.Remove(cfg); err != nil {
		t.Fatal(err)
	}
	tree := treeWith(t, root, map[string]string{
		"cfg":           "a\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3 >/dev/null;" + reads,
	})

	got := CheckTreeOf(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), root, "HEAD", tree)

	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %s %q (%s), want deny test-weakened", got.Verdict, got.Cause, got.Reason)
	}
}
