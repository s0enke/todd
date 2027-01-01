package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A checkpoint denies a test that passed at the skip base and fails now
// (Q119), also when the tree is green because the test failed at HEAD too, so
// its failure does not count (#561, #1341).
func TestCheckpointDeniesATestBrokenSinceTheSkipBase(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cache on macOS (#1822)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const fails = "two() {\n\techo 1\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      greenAdd,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"two.toy":       fails,
		"two_test.toy":  ". ./two.toy\ntest_two() {\n\t[ \"$(two)\" = 2 ]\n}\n",
	})
	fixture.WriteFile(t, filepath.Join(root, "two.toy"), "two() {\n\techo 2\n}\n")
	if err := base.Skipped(git.Adapter{}, toy.Toy{}, root); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "two.toy"), fails)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "add() {\n\techo $(($2 + $1))\n}\n")

	got := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTANTS=off"}), root, "HEAD")

	if got.Verdict != "deny" || got.Cause != "breaks-passing-test" {
		t.Errorf("got %+v, want deny breaks-passing-test", got)
	}
}
