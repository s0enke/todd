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

// A changed file the record holds no content of is set back from HEAD in
// the base's tree when HEAD's hash is the record's (#1589), and the store
// keys it so: a second change of it is the same base tree, and nothing
// runs again.
func TestAtBaseKeysASetBackFileByTheLastGreens(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "zero.toy": toyZero, "calc_test.toy": toyTest, "a.txt": "1\n"})
	since := base.Of(toddignore.VCS, toy.Toy{}, root)
	var names [][]string
	l := atBaseNames{namesStored{namesSeen{names: &names}}}
	c := config()
	c.Cache = t.TempDir()
	units := []lang.Unit{{Package: ".", Test: "test_add"}}
	for _, content := range []string{"2\n", "3\n"} {
		fixture.WriteFile(t, filepath.Join(root, "a.txt"), content)
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root} // each check scans the tree anew
		if _, problem := atBase(toddignore.VCS, l, c, root, since)(units); problem != "" {
			t.Fatal(problem)
		}
	}

	if len(names) != 1 {
		t.Errorf("runs %v; want test_add run once: the base's tree is the same", names)
	}
}
