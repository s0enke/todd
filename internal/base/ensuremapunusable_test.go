package base

import (
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A map of the base that Map does not take is none: the base's tree is
// mapped again (#1422).
func TestEnsureMapReplacesAMapMapDoesNotTake(t *testing.T) {
	for name, tree := range map[string]func(environment string) covermap.Tree{
		"another environment's (#1833)": func(string) covermap.Tree { return covermap.Tree{Environment: "another"} },
		"from before Layout (#1648)": func(environment string) covermap.Tree {
			return covermap.Tree{Environment: environment, Shapes: map[string]lang.Shape{"calc.toy": {Funcs: map[string]lang.Func{"add": {From: 1, To: 3}}}}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			root, repo := vcstest.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"})
			l, c := toy.Toy{}, runner.ForEditOf(git.Adapter{}, runner.LoadConfig(), toy.Toy{}, root)
			old := covermap.Taken{Tree: tree(runner.MapEnvironment(l, c, root)), Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_old"}}}}
			if err := covcache.Write(root, mapFile, old); err != nil {
				t.Fatal(err)
			}

			EnsureMap(repo, l, c, root)

			if m, ok := Map(l, c, root); !ok || len(m.Map.Units) != 1 || m.Map.Units[0].Test != "test_add" {
				t.Errorf("got the map (%v) of units %v, want the base's test_add", ok, m.Map.Units)
			}
		})
	}
}
