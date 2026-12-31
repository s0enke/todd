package runwire

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// The port as todd wires it runs in a copy of the tree asked for, which it
// removes, and keeps the map: asked again, it runs nothing.
func TestMapsRunsInItsOwnCopy(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo 1\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_all() {\n\t:\n}\n",
	})
	log := filepath.Join(t.TempDir(), "log")
	m := runner.Maps(runner.Kept, git.Adapter{}, toytest.PassesAsked{Log: log}, runner.LoadConfig())
	q := testrun.MapQ{Root: root, Files: map[string]string{"calc.toy": "edited\n"}}

	first, again := m.Map(q), m.Map(q)

	if first.Problem != "" || !slices.Equal(toytest.NamesOf(first.Ran), []string{"test_all"}) || again.Problem != "" || again.Ran != nil || !slices.Equal(toytest.NamesOf(again.Map.Units), []string{"test_all"}) {
		t.Errorf("got %+v, then %+v; want test_all run once and in both maps", first, again)
	}
	b, _ := os.ReadFile(log)
	dir, content, _ := strings.Cut(string(b), "\n")
	if content != "edited\n" {
		t.Errorf("the run saw calc.toy %q, want the edited one, once", content)
	}
	if _, err := os.Stat(dir); dir == root || !os.IsNotExist(err) {
		t.Errorf("ran in %q (stat: %v), want a copy that is gone", dir, err)
	}
}

// A tree that cannot be copied, or a copy that cannot be read, is a problem.
func TestMapsOfNoTreeIsAProblem(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	none := filepath.Join(t.TempDir(), "none")
	l, c := toytest.PassesAsked{Log: filepath.Join(t.TempDir(), "log")}, runner.LoadConfig()

	if a := runner.Maps(runner.Kept, git.Adapter{}, l, c).Map(testrun.MapQ{Root: none}); !strings.Contains(a.Problem, "could not copy the project") {
		t.Errorf("no tree: got %+v, want the copy's problem", a)
	}
	if a, _ := runner.MapIn(runner.Kept, git.Adapter{}, l, c, none, testrun.MapQ{Root: t.TempDir()}); !strings.Contains(a.Problem, "could not read the shadow copy") {
		t.Errorf("no copy: got %+v, want the scan's problem", a)
	}
}

// The tree that mapIn gives is the scanned copy's, in the environment of
// the project's runs: another environment's map is stale (#967, #1786).
func TestMapInGivesTheScannedTree(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo 1\n}\n"})
	l, c := toytest.PassesAsked{Log: filepath.Join(t.TempDir(), "log")}, runner.LoadConfig()
	c.Env, c.ExecPrefix = []string{"A=1"}, "env B=1" // so that the environment is not empty

	_, now := runner.MapIn(runner.Kept, git.Adapter{}, l, c, root, testrun.MapQ{Root: root})

	if now.Files["calc.toy"] == "" || now.Environment != runner.MapEnvironment(l, c, root) {
		t.Errorf("got files %v, environment %q; want calc.toy in the project's", now.Files, now.Environment)
	}
}
