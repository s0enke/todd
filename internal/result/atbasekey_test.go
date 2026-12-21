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

// atBase stores its pass under the base's key, never the tree's on disk: a
// run of the tree after it runs test_add again and sees it fail (#1514).
func TestAtBaseKeyIsNotTheTree(t *testing.T) {
	root, _ := toyProject(t)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), toySub)
	since := base.Of(toddignore.VCS, toy.Toy{}, root)
	var names [][]string
	l := atBaseNames{namesStored{namesSeen{names: &names}}}
	c := config()
	c.Cache = t.TempDir()
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	units := []lang.Unit{{Package: ".", Test: "test_add"}}
	if _, problem := atBase(toddignore.VCS, l, c, root, since)(units); problem != "" {
		t.Fatal(problem)
	}

	_, _, results, _, problem := runner.UnitsIn(toddignore.VCS, l, c, root, map[string]string{}, root, units)

	if passed, ok := results[lang.UnitID{".", "test_add"}]; problem != "" || !ok || passed || len(names) != 2 {
		t.Errorf("results %v %q, runs %v; want test_add run again and failed: calc.toy subtracts now", results, problem, names)
	}
}
