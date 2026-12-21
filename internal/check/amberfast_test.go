package check

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

// A production edit on an amber tree whose dirty run ends in a compile error
// is allowed amber at the dirty run (#606): no affected run follows.
func TestAmberEditWithCompileErrorIsAllowedAtTheDirtyRun(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	log := filepath.Join(t.TempDir(), "runs")
	c := runner.LoadConfig()
	c.TestTimeout = 10 * time.Second
	c.Base = "HEAD"
	before := judge.State{Result: lang.Amber, Cause: "compile-error"}

	got := checkRed(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, runsLogged{log: log}, c, root, "calc.toy", "add() {\n", before)

	b, _ := os.ReadFile(log)
	runs := strings.Fields(string(b))
	if got.Verdict != "allow" || got.Cause != "amber" || !slices.Equal(runs, []string{"dirty"}) {
		t.Errorf("got %+v, runs %v; want amber allowed after the dirty run alone", got, runs)
	}
}
