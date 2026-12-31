package check

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A failing package's test changed since the skip base is not named broken
// (roborev 1573, Q119); an unchanged one that passed there still is.
func TestSkipBaseLeavesOutAFailingPackagesChangedTest(t *testing.T) {
	for _, tc := range []struct {
		name  string
		other string // another test file of the package; "" none
		want  string // names broken; "" none
	}{
		{"its only former pass changed", "", ""},
		{"an unchanged sibling passed", "test_other() {\n\t:\n}\n", "test_other"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			tree := map[string]string{
				"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
			}
			if tc.other != "" {
				tree["other_test.toy"] = tc.other
			}
			root := fixture.Committed(t, tree)
			if err := base.Skipped(git.Adapter{}, toy.Toy{}, root); err != nil {
				t.Fatal(err)
			}
			files := map[string]string{
				"calc.toy":      "add() {\n\tif true\n}\n",
				"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n",
			}
			after := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{".", ""}: false}}

			v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, files, after)

			if tc.want == "" {
				if ok {
					t.Errorf("got %+v; want none broken", v)
				}
				return
			}
			if !ok || v.Cause != "breaks-passing-test" || !strings.HasPrefix(v.Reason, tc.want+" passed before") {
				t.Errorf("got %+v, %v; want %s alone broken", v, ok, tc.want)
			}
		})
	}
}
