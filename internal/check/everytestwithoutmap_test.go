package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

// A production edit on a tree that was not green runs the affected tests
// after it (#222, Q67). Without a map of HEAD (it does not build) every
// test is affected, here test_other, which leaves a marker file when it
// runs.
func TestCheckRedRunsEveryTestWithoutAMapWhenNotGreenBefore(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":       "add() {\n\techo $(($1 + $2))\n",
		"calc_test.toy":  ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"other_test.toy": "test_other() {\n\t: > \"$TODD_MARK\"\n}\n",
	})
	mark := filepath.Join(t.TempDir(), "other-ran")
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark})

	checkRed(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n", judge.State{Result: lang.Amber, Cause: "compile-error", Units: map[lang.UnitID]bool{}})

	if _, err := os.Stat(mark); err != nil {
		t.Errorf("test_other did not run (%v), want every test without a map of HEAD", err)
	}
}
