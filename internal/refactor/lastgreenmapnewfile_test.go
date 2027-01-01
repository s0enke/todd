package refactor

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A green test edit that adds a test file moves the record and not the map
// (#1318): the map has nothing of its test, so a removal in its package
// can't be judged on the map, and todd names the test.
func TestLastGreenMapLacksATestOfANewFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	shapes, err := toy.Toy{}.Tests([]byte(toyTests))
	if err != nil {
		t.Fatal(err)
	}
	head := covermap.Taken{
		Tree: covermap.Tree{
			Files: map[string]string{"calc.toy": covermap.FileHash([]byte(toyCalc)), "calc_test.toy": covermap.FileHash([]byte(toyTests))},
			Tests: map[string]covermap.TestFile{"calc_test.toy": {Tests: shapes}},
		},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}},
			{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 6, To: 6}}},
		}},
	}
	if err := runwire.Kept.SaveHead(root, head); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "more_test.toy"), ". ./calc.toy\ntest_more() {\n\t[ \"$(sub 9 2)\" = 7 ]\n}\n")
	since := base.Of(git.Adapter{}, toy.Toy{}, root) // the last green has more_test.toy
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "# calc\nadd() {\n"+toyAddLine+"\n}\nsub() {\n}\n")

	_, problem := base.LastGreenMap(runwire.Kept, git.Adapter{}, toy.Toy{}, runner.Config{}, root, since)

	if want := "todd has no map of the last green's test_more to judge it against (#1315)"; problem != want {
		t.Errorf("problem = %q, want %q", problem, want)
	}
}
