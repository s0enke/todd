package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

// An edit to a testing helper's code is judged as a test edit (#629): one
// that adds a function no test runs is no untested change.
func TestEditToTestPackageIsATestEdit(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	seed := "seed() {\n\techo 1\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":            "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":       ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"fixture/fixture.toy": seed,
	})
	if err := Kept.SaveHead(root, covermap.Cache{TestPackages: []string{"fixture"}}); err != nil {
		t.Fatal(err)
	}
	l := testPackaged{listed: "fixture", log: filepath.Join(t.TempDir(), "runs")}

	v := checkEdit(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, l, runner.ForEdit(runner.LoadConfig(), l, root), root, "fixture/fixture.toy", seed+"three() {\n\techo 3\n}\n")

	if v.Verdict != "allow" || v.Cause != "refactor" {
		t.Errorf("got %+v, want allow refactor", v)
	}
}
