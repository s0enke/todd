package base

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// An edit's check whose base has no map of its own maps the base's tree:
// the record's, or T0's before the first record. HEAD's map, a cache of
// another tree, decides nothing, kept or wiped (#1422, ADR 0011).
func TestEnsureMapMapsTheBasesTree(t *testing.T) {
	const both = "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	const tests = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	const more = tests + "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
	for _, tc := range []struct {
		name         string
		record, head bool
	}{
		{"a record, HEAD's map kept", true, true},
		{"a record, HEAD's map wiped", true, false},
		{"T0 only, HEAD's map kept", false, true},
		{"T0 only, HEAD's map wiped", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			root, repo := vcstest.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": tests})
			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), both)
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), more)
			l, c := toy.Toy{}, runner.ForEdit(repo, runner.LoadConfig(), toy.Toy{}, root)
			Of(repo, l, root) // the first check saves T0
			if tc.record {
				r, _ := Next(l, Record{}, map[string]string{"calc.toy": both, "calc_test.toy": more}, Step{})
				if err := Save(root, r); err != nil {
					t.Fatal(err)
				}
			}
			if tc.head {
				if err := runwire.Kept.SaveHead(root, covermap.Taken{Tree: covermap.Tree{Environment: runner.MapEnvironment(l, c, root)}, Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_head"}}}}); err != nil {
					t.Fatal(err)
				}
			}
			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "add() {\n\techo $(($1 + $2))\n}\n") // a removal goes on

			EnsureMap(runwire.Kept, repo, l, c, root)

			m, ok := Map(runwire.Kept, l, c, root)
			ran := map[string]bool{}
			for _, u := range m.Map.Units {
				ran[u.Test] = len(u.Ran) > 0
			}
			if !ok || !m.Tree.Holds("calc.toy", []byte(both)) || len(ran) != 2 || !ran["test_add"] || !ran["test_sub"] {
				t.Errorf("got the map (%v) of units %v, want one of the base's tree with test_add and test_sub", ok, m.Map.Units)
			}
		})
	}
}

// The base's own map stays: it is not built again (#1422).
func TestEnsureMapKeepsTheBasesMap(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root, repo := vcstest.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
	l, c := toy.Toy{}, runner.ForEdit(repo, runner.LoadConfig(), toy.Toy{}, root)
	if err := runwire.Kept.SaveLastGreen(root, covermap.Taken{Tree: covermap.Tree{Environment: runner.MapEnvironment(l, c, root)}, Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_own"}}}}); err != nil {
		t.Fatal(err)
	}

	EnsureMap(runwire.Kept, repo, l, c, root)

	if m, _ := Map(runwire.Kept, l, c, root); len(m.Map.Units) != 1 || m.Map.Units[0].Test != "test_own" {
		t.Errorf("got the units %v, want the map's own test_own", m.Map.Units)
	}
}

// A check that is no edit's has a commit as its base (#562): it writes no
// map of the last green, which an edit's check would take for its own.
func TestEnsureMapWritesNoneForACommit(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root, repo := vcstest.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
	c := runner.ForEdit(repo, runner.LoadConfig(), toy.Toy{}, root)
	c.T0 = false

	EnsureMap(runwire.Kept, repo, toy.Toy{}, c, root)

	if m, ok := runwire.Kept.LastGreen(root); ok {
		t.Errorf("got the map %+v, want none", m)
	}
}
