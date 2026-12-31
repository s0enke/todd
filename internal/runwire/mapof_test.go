package runwire

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// MapOf gives the map of the port's run together with the tree that the run
// read: a start saves the map of its own run, with its tree (#1700). It runs
// in a copy, which it removes.
func TestMapOfGivesTheMapAndItsTree(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo 1\n}\n"})
	log := filepath.Join(t.TempDir(), "log")

	a, tree := runner.MapOf(runner.Kept, git.Adapter{}, toytest.PassesAsked{Log: log}, runner.LoadConfig(), testrun.MapQ{Root: root, Files: map[string]string{"calc.toy": "edited\n"}})

	if a.Problem != "" || !slices.Equal(toytest.NamesOf(a.Map.Units), []string{"test_all"}) {
		t.Errorf("got %+v, want the map of test_all", a)
	}
	if want := covermap.FileHash([]byte("edited\n")); tree.Files["calc.toy"] != want {
		t.Errorf("tree %v, want calc.toy as the run read it", tree.Files)
	}
	b, _ := os.ReadFile(log)
	dir, _, _ := strings.Cut(string(b), "\n")
	if _, err := os.Stat(dir); dir == "" || dir == root || !os.IsNotExist(err) {
		t.Errorf("ran in %q (stat: %v), want a copy that is gone", dir, err)
	}
}

// A tree that cannot be copied is the problem of the answer, with no tree.
func TestMapOfNoTreeIsAProblem(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	a, tree := runner.MapOf(runner.Kept, git.Adapter{}, toytest.PassesAsked{Log: filepath.Join(t.TempDir(), "log")}, runner.LoadConfig(), testrun.MapQ{Root: filepath.Join(t.TempDir(), "none")})

	if !strings.Contains(a.Problem, "could not copy the project") || tree.Files != nil {
		t.Errorf("got %+v of tree %v, want the problem of the copy and no tree", a, tree.Files)
	}
}
