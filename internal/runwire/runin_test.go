package runwire

import (
	"os"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// oneUnit is toy whose coverage run prints that test_add passed.
type oneUnit struct{ toy.Toy }

func (oneUnit) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"printf", "pass test_add\n"}}
}

// CoverageRunIn runs in the copy its caller made, which it leaves there, and
// gives the tree it scanned: the one its results are of (#1767). So too if
// no unit is stale and it runs none.
func TestCoverageRunInGivesItsTree(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t:\n}\n",
	})
	edited := "add() {\n\techo $(($2 + $1))\n}\n"
	files := map[string]string{"calc.toy": edited}
	shadow, problem := runner.ShadowWith(git.Adapter{}, root, files)
	if problem != "" {
		t.Fatal(problem)
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	l, c := oneUnit{}, runner.LoadConfig()
	c.Env, c.ExecPrefix = []string{"A=1"}, "env B=1" // so that the tree's environment is not empty
	for _, tc := range []struct {
		name string
		ran  []string
	}{
		{"no map yet", []string{"test_add"}},
		{"nothing stale", nil},
	} {
		m, tree, ran, timedOut, problem := runner.CoverageRunIn(runner.Kept, git.Adapter{}, l, c, root, shadow, files, nil, false)
		var names []string
		for _, u := range ran {
			names = append(names, u.Test)
		}
		if problem != "" || timedOut || len(m.Units) != 1 || !slices.Equal(names, tc.ran) {
			t.Errorf("%s: map %v, ran %v, timed out %v, problem %q; want ran %v", tc.name, m.Units, names, timedOut, problem, tc.ran)
		}
		if tree.Files["calc.toy"] != covermap.FileHash([]byte(edited)) || tree.Environment != runner.MapEnvironment(l, c, root) {
			t.Errorf("%s: calc.toy %q, environment %q; want those of the copy", tc.name, tree.Files["calc.toy"], tree.Environment)
		}
		if _, err := os.Stat(shadow); err != nil {
			t.Errorf("%s: the caller's copy is gone: %v", tc.name, err)
		}
	}
}
