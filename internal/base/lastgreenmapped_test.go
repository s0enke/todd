package base

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// testDeps is toy whose dependency list is calc_test.toy as the tree it
// runs in has it: package p depends on it.
type testDeps struct{ toy.Toy }

func (testDeps) DepsCommand() []string { return []string{"cat", "calc_test.toy"} }

func (testDeps) ParseDeps(stdout []byte) (map[string][]string, error) {
	return map[string][]string{"p": {string(stdout)}}, nil
}

// A green test edit moves the record and leaves the map behind: the map
// of the last green is run on its tree, a test file new since left out,
// and written beside the record with that tree's deps (#1579).
func TestLastGreenMappedMapsTheLastGreensTree(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n"
	green := tests + "\t[ \"$(sub 3 3)\" = 0 ]\n}\n"
	root, repo := vcstest.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": tests + "\t[ \"$(sub 2 2)\" = 0 ]\n}\n"})
	r, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": calc, "calc_test.toy": green}, Step{Allowed: true, Green: true, Judged: true})
	if err := Save(root, r); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), tests+"\t[ \"$(sub 3 2)\" = 2 ]\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "more_test.toy"), ". ./calc.toy\ntest_more() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n")
	repo.Paths = append(repo.Paths, "more_test.toy")

	problem := LastGreenMapped(runwire.Kept, repo, testDeps{}, runner.LoadConfig(), root)

	if problem != "" {
		t.Fatalf("problem %q, want none", problem)
	}
	m, _ := Map(runwire.Kept, toy.Toy{}, runner.LoadConfig(), root)
	if want, _ := (toy.Toy{}).Tests([]byte(green)); !reflect.DeepEqual(m.Tree.Tests["calc_test.toy"].Tests, want) {
		t.Errorf("map's tests %v, want the last green's %v", m.Tree.Tests["calc_test.toy"].Tests, want)
	}
	if _, ok := m.Tree.Tests["more_test.toy"]; ok {
		t.Errorf("map's tests hold more_test.toy, new since the last green")
	}
	if !slices.ContainsFunc(m.Map.Units, func(u lang.Unit) bool { return u.Test == "test_sub" && len(u.Ran) > 0 }) {
		t.Errorf("map's units %v, want test_sub's run", m.Map.Units)
	}
	if want := map[string][]string{"p": {green}}; !reflect.DeepEqual(m.Deps, want) {
		t.Errorf("map's deps %v, want the last green's %v", m.Deps, want)
	}
}

// A run with a problem writes no map and returns the problem.
func TestLastGreenMappedReturnsTheRunsProblem(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := filepath.Join(t.TempDir(), "gone") // cannot be copied

	problem := LastGreenMapped(runwire.Kept, noRepoAt(t, root), testDeps{}, runner.LoadConfig(), root)

	if problem == "" {
		t.Error("no problem, want the run's")
	}
	if m, ok := Map(runwire.Kept, toy.Toy{}, runner.LoadConfig(), root); ok {
		t.Errorf("map %+v, want none", m)
	}
}
