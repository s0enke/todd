package result

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// atBaseNames is namesStored that records the units each units run
// names: atBase's runs.
type atBaseNames struct{ namesStored }

func (k atBaseNames) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	var names []string
	for _, u := range units {
		names = append(names, u.Test)
	}
	*k.names = append(*k.names, names)
	return k.Toy.UnitsCommand(limit, units)
}

// atBase runs units plainly in the tree as it was at the base, not the tree
// on disk: test_add passes there though calc.toy now subtracts. A second
// check on the same tree takes the stored result and runs nothing (#1514).
func TestAtBase(t *testing.T) {
	root, _ := toyProject(t)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), toySub)
	since := base.Of(toddignore.VCS, toy.Toy{}, root)
	var names [][]string
	l := atBaseNames{namesStored{namesSeen{names: &names}}}
	c := config()
	c.Cache = t.TempDir()
	for range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root} // a check
		results, problem := atBase(toddignore.VCS, l, c, root, since)([]lang.Unit{{Package: ".", Test: "test_add"}})
		if problem != "" {
			t.Fatal(problem)
		}
		if passed, ok := results[lang.UnitID{".", "test_add"}]; !ok || !passed {
			t.Errorf("results %v, want test_add passed", results)
		}
	}
	if len(names) != 1 {
		t.Errorf("runs %v, want one", names)
	}
}
