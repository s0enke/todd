package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The checkpoint takes a testing helper's kind from the listings of the tree
// it judges and of its base; HEAD's map is no source, so the kind is the
// same with and without one that marks the dir (#1684): a function no test
// runs, added to the helper, is a test-only change.
func TestCheckpointTakesTheHelperKindFromTheJudgedTree(t *testing.T) {
	for _, tc := range []struct {
		name   string
		marked []string // nil: no map
	}{
		{"a map that marks the dir", []string{"fixture"}},
		{"no map", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("TODD_EXEC", "")
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			seed := "seed() {\n\techo 1\n}\n"
			root := fixture.Committed(t, map[string]string{
				"calc.toy":            "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy":       ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
				"fixture/fixture.toy": seed,
			})
			if tc.marked != nil {
				if err := runwire.Kept.SaveHead(root, covermap.Taken{TestPackages: tc.marked}); err != nil {
					t.Fatal(err)
				}
			}
			fixture.WriteFile(t, filepath.Join(root, "fixture/fixture.toy"), seed+"three() {\n\techo 3\n}\n")
			l := treeListed{testPackaged{listed: "fixture", log: filepath.Join(t.TempDir(), "runs")}}

			got := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, l, runner.LoadConfig(), root, "HEAD")

			if got.Verdict != "allow" || got.Cause != "refactor" {
				t.Errorf("got %+v, want allow refactor", got)
			}
		})
	}
}
