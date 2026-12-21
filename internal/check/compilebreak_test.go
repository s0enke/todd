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
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

// runsLogged is toy, appending the name of each run to log before it runs:
// dirty, all, units, map or deps.
type runsLogged struct {
	toy.Toy
	log string
}

func (k runsLogged) logged(run string, argv []string) []string {
	return append([]string{"sh", "-c", `echo "$1" >> "$2"; shift 2; exec "$@"`, "sh", run, k.log}, argv...)
}

func (k runsLogged) NamedTestsCommand(limit time.Duration, names []string) []string {
	return k.logged("dirty", k.Toy.NamedTestsCommand(limit, names))
}
func (k runsLogged) TestCommand(limit time.Duration) []string {
	return k.logged("all", k.Toy.TestCommand(limit))
}
func (k runsLogged) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.logged("units", k.Toy.UnitsCommand(limit, units))
}
func (k runsLogged) DepsCommand() []string { return k.logged("deps", k.Toy.DepsCommand()) }
func (k runsLogged) Units(limit time.Duration, units []lang.Unit) *lang.Analysis {
	a := k.Toy.Units(limit, units)
	if a != nil {
		a.Argv = k.logged("map", a.Argv)
	}
	return a
}

// A production edit on a red tree that stops tests building, one of which
// passed before, is denied at the dirty run (#1132): only the tests of the
// unbuilt package run again, on the tree before (Q67), and no affected run
// follows.
func TestRedEditThatStopsTheBuildDeniesAtTheDirtyRun(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	log := filepath.Join(t.TempDir(), "runs")
	c := runner.LoadConfig()
	c.TestTimeout = 10 * time.Second
	c.Base = "HEAD"
	before := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{}}

	got := checkRed(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, runsLogged{log: log}, c, root, "calc.toy", "add() {\n", before)

	b, _ := os.ReadFile(log)
	runs := strings.Fields(string(b))
	if got.Cause != "breaks-build" || !slices.Equal(runs, []string{"dirty", "units"}) {
		t.Errorf("got %+v, runs %v; want breaks-build after the dirty run and the rerun before", got, runs)
	}
}

// A production edit on a red tree that stops tests building, none of which
// passed before, goes on to the affected run (#222), and the tests of the
// unbuilt package run again on the tree before once (#1132).
func TestRedEditThatStopsTheBuildOfFailingTestsRunsOn(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 - $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	log := filepath.Join(t.TempDir(), "runs")
	c := runner.LoadConfig()
	c.TestTimeout = 10 * time.Second
	c.Base = "HEAD"
	before := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{}}

	got := checkRed(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, runsLogged{log: log}, c, root, "calc.toy", "add() {\n", before)

	b, _ := os.ReadFile(log)
	runs := strings.Fields(string(b))
	if got.Cause == "breaks-passing-test" || !slices.Equal(runs, []string{"dirty", "units", "all"}) {
		t.Errorf("got %+v, runs %v; want the dirty run, one rerun before and the affected run", got, runs)
	}
}
