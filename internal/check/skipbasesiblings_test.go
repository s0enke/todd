package check

import (
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// allUnits is toy whose units run gives every test's result, as a Go
// parent's run gives its subtests' (#1525).
type allUnits struct{ toy.Toy }

func (allUnits) UnitsCommand(limit func([]lang.Unit) time.Duration, _ []lang.Unit) []string {
	return toy.Toy{}.UnitsCommand(limit, []lang.Unit{{Package: "."}})
}

// Only a failing unit that passed at the skip base is named broken (#1525):
// a unit the run gives that was not asked for, such as a passing sibling
// subtest, is not, so a fresh run and a stored result agree.
func TestSkipBaseNamesOnlyTheFailingUnits(t *testing.T) {
	for _, tc := range []struct {
		name   string
		expect string // what test_add expects add 2 3 to give at the skip base
		edit   map[string]string
		want   string // names broken; "" none
	}{
		{"failing at the skip base too", "6", map[string]string{"more.toy": "mul() {\n\t:\n}\n"}, ""},
		{"passed at the skip base", "5", subtracts, "test_add"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":       "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy":  ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = " + tc.expect + " ]\n}\n",
				"other_test.toy": "test_other() {\n\t:\n}\n",
				"more.toy":       "mul() {\n\techo $(($1 * $2))\n}\n",
			})
			if err := base.Skipped(git.Adapter{}, toy.Toy{}, root); err != nil {
				t.Fatal(err)
			}
			after := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{".", "test_add"}: false, {".", "test_other"}: true}}

			v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, allUnits{}, skipBaseConfig(), root, tc.edit, after)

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
