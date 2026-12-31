package runwire

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
)

// A coverage run stores each passing test's result for its tree like a
// units run (Q98, #594): a units run of those tests on the same tree in the
// next check runs only the failed one, which may have panicked: a units run
// tells that apart.
func TestCoverageRunStoresItsResults(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\tfalse\n}\n",
	})
	k := toytest.AskedUnits{Asked: filepath.Join(t.TempDir(), "asked")}
	c := runner.LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
	if _, _, _, problem := coverageRun(git.Adapter{}, k, c, root, nil, nil, true); problem != "" {
		t.Fatal(problem)
	}
	c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root} // the next check

	r, _, results, problem := runner.UnitsRunBy(git.Adapter{}, k, c, root, nil, []lang.Unit{{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_sub"}})

	if asked := toytest.AskedLines(t, k.Asked); problem != "" || !slices.Equal(asked, []string{"test_sub"}) || r != lang.Green || len(results) != 2 {
		t.Errorf("asked %q, result %v, results %v, problem %q; want test_sub asked, green", asked, r, results, problem)
	}
}
