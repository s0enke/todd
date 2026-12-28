package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A test edit that ends red on a tree with changes since HEAD maps the last
// green's own tree, here T0's, before its later runs read the map (#1422).
func TestTestEditOnDirtyTreeMapsTheLastGreen(t *testing.T) {
	const both = "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	const tests = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": tests})
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), both)

	v := checkTest(git.Adapter{}, toy.Toy{}, runner.ForEditOf(git.Adapter{}, runner.LoadConfig(), toy.Toy{}, root), root, "calc_test.toy", tests+"test_sub() {\n\t[ \"$(sub 3 2)\" = 2 ]\n}\n")

	m, ok := covcache.Read[covermap.Taken](root, "last-green-map.json")
	if v.Verdict != "allow" || !ok || !m.Tree.Holds("calc.toy", []byte(both)) || len(m.Map.Units) != 1 {
		t.Errorf("got %+v, the map (%v) of units %v; want an allow and T0's map, with test_add alone", v, ok, m.Map.Units)
	}
}
