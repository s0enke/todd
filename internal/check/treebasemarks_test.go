package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A checkpoint takes the base's marks from one listing of the base's tree,
// never from HEAD's map (Q104, #1684): HEAD's map marks a dir HEAD's tree
// does not, and a tree that adds the mark with new code there meets the
// production gate.
func TestCheckpointTakesTheMarksOfTheBasesTree(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	seed := "seed() {\n\techo 1\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":            "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":       ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"fixture/fixture.toy": seed,
	})
	if err := runwire.Kept.SaveHead(root, covermap.Taken{TestPackages: []string{"fixture"}}); err != nil { // stale: HEAD's tree marks no dir
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "fixture", "fixture.toy"), "#toy:testing\n"+seed+"three() {\n\techo 3\n}\n")

	v := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "HEAD")

	if v.Verdict != "deny" || v.Cause != "untested-change" {
		t.Errorf("got %+v, want the production gate's deny", v)
	}
}
