package check

import (
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A changed test leaves out of the judgement only its own unit (#1207): a
// test named alike in another package that broke since the skip base is
// denied. With no map the changed test's package is unknown, and it leaves
// out the units of its name.
func TestChangedTestLeavesOutOnlyItsOwnUnit(t *testing.T) {
	for _, tc := range []struct {
		name    string
		mapped  bool
		failing lang.UnitID
		broken  bool
	}{
		{"same name in another package", true, lang.UnitID{"sub", "test_add"}, true},
		{"another test in its package", true, lang.UnitID{".", "test_other"}, true},
		{"its own unit", true, lang.UnitID{".", "test_add"}, false},
		{"no map", false, lang.UnitID{".", "test_add"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":          "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy":     ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
				"other_test.toy":    "test_other() {\n\t:\n}\n",
				"sub/calc_test.toy": "test_add() {\n\t:\n}\n",
			})
			if err := base.Skipped(git.Adapter{}, toy.Toy{}, root); err != nil {
				t.Fatal(err)
			}
			if tc.mapped {
				if err := runwire.Kept.SaveHead(root, covermap.Taken{Map: lang.CoverageMap{Packages: map[string]string{".": ".", "sub": "sub"}}}); err != nil {
					t.Fatal(err)
				}
			}
			files := map[string]string{"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n"}
			after := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{tc.failing: false}}

			v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, files, after)

			if ok != tc.broken || ok && v.Cause != "breaks-passing-test" {
				t.Errorf("got %+v, %v; want broken %v", v, ok, tc.broken)
			}
		})
	}
}
