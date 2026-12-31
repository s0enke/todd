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

// A changed test in a real folder that is a link at the base is judged at its
// path as the tree has it (#1963, roborev 4267), and what lies behind the
// link stays as it is: here a link to a folder of the project, and one to a
// folder outside.
func TestTestsSinceBaseWhereAFolderWasALink(t *testing.T) {
	behind := "test_real() {\n\t[ 1 = 1 ]\n}\n"
	outside := t.TempDir()
	fixture.WriteFile(t, filepath.Join(outside, "new_test.toy"), behind)
	for name, to := range map[string]string{"inside": "real", "outside": outside} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // the cache dir on macOS: not the user's
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := treeOfProject(t, map[string]string{"real/new_test.toy": behind})
			tests := filepath.Join(root, "tests")
			linkTo(t, tests, to)
			fixture.Git(t, root, "add", "tests")
			fixture.Git(t, root, "commit", "-qm", "link")
			if err := os.Remove(tests); err != nil {
				t.Fatal(err)
			}
			fixture.WriteFile(t, filepath.Join(tests, "new_test.toy"), "test_new() {\n\t[ 2 = 2 ]\n}\n")
			c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"})
			c.Base = "HEAD"

			got := testsSinceBase(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root)

			if got.Verdict != "allow" {
				t.Errorf("got %s %q (%s), want an allow", got.Verdict, got.Cause, got.Reason)
			}
			has(t, filepath.Join(outside, "new_test.toy"), behind)
		})
	}
}
