package result

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// The base's tree has no file new since: atBase's stored pass is not the
// result of a tree with that file empty, which runs again (roborev 1471).
func TestAtBaseKeysNewFileRemoved(t *testing.T) {
	root, _ := toyProject(t)
	since := base.Of(toddignore.VCS, toy.Toy{}, root)
	fixture.WriteFile(t, filepath.Join(root, "new.toy"), "new() {\n\ttrue\n}\n")
	var names [][]string
	l := atBaseNames{namesStored{namesSeen{names: &names}}}
	c := config()
	c.Cache = t.TempDir()
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	units := []lang.Unit{{Package: ".", Test: "test_add"}}
	if _, problem := atBase(toddignore.VCS, l, c, root, since)(units); problem != "" {
		t.Fatal(problem)
	}

	runner.UnitsIn(toddignore.VCS, l, c, root, map[string]string{"new.toy": ""}, root, units)

	if len(names) != 2 {
		t.Errorf("runs %v, want two: the tree with new.toy empty is not the base's", names)
	}
}

// atBase keys its run by the base's tree: each file changed since at its
// base content, a file new since removed. That tree takes the stored
// result; the tree with the new file as on disk runs again (roborev 1471).
func TestAtBaseKeyIsTheBase(t *testing.T) {
	root, _ := toyProject(t)
	since := base.Of(toddignore.VCS, toy.Toy{}, root)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), toySub)
	fixture.WriteFile(t, filepath.Join(root, "new.toy"), "new() {\n\ttrue\n}\n")
	var names [][]string
	l := atBaseNames{namesStored{namesSeen{names: &names}}}
	c := config()
	c.Cache = t.TempDir()
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	units := []lang.Unit{{Package: ".", Test: "test_add"}}
	if _, problem := atBase(toddignore.VCS, l, c, root, since)(units); problem != "" {
		t.Fatal(problem)
	}

	runner.UnitsIn(toddignore.VCS, l, c, root, map[string]string{"calc.toy": toyCalc, "new.toy": runner.Removed}, root, units)
	hit := len(names) == 1
	runner.UnitsIn(toddignore.VCS, l, c, root, map[string]string{"calc.toy": toyCalc}, root, units)

	if !hit || len(names) != 2 {
		t.Errorf("runs %v; want the base's tree stored and the tree with new.toy run again", names)
	}
}
