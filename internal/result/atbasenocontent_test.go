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

// A changed file the last green had but neither the record nor HEAD holds
// the content of stays as on disk in the base's tree (#1589), so the store
// keys it by its content on disk: a second change of it is another tree,
// and its units run again (roborev 1966).
func TestAtBaseKeysANoContentFileAsOnDisk(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	files := map[string]string{"calc.toy": toyCalc, "zero.toy": toyZero, "calc_test.toy": toyTest, "a.txt": "1\n"}
	root := fixture.Committed(t, files)
	files["a.txt"] = "0\n" // the last green's, not HEAD's
	recordTree(t, root, files)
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

	if len(names) != 2 {
		t.Errorf("runs %v; want test_add run for each content of a.txt", names)
	}
}
