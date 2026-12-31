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
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// mapless is a language whose coverage map run fails, with the methods of
// lang.Language only: it does not name the package of a test file (#1917).
type mapless struct{ lang.Language }

func (mapless) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", "exit 1"}}
}

// An edit's check that cannot map the last green does not know the package of
// the changed test, test_add of "." (#1422). A failing test_add is the changed
// one only if no other package can have it: none ran a test_add, and none
// failed as a whole, which hides its tests. Else the check has no verdict.
// test_old failed at the skip base too.
func TestSkipBaseWithoutAMapOfTheLastGreen(t *testing.T) {
	type units = map[lang.UnitID]bool
	noMap := mapless{toy.Toy{}}
	for _, tc := range []struct {
		name       string
		l          lang.Language
		checkpoint bool
		units      units
		cause      string // "" for none broken
		reason     string // a part of it
	}{
		{"another package ran the name", noMap, false, units{{".", "test_add"}: true, {"sub", "test_add"}: false}, "todd-error", "which package's test_add was changed"},
		{"another package does not build", noMap, false, units{{".", ""}: false, {"sub", "test_add"}: false}, "todd-error", "try the edit again"},
		{"another package with old failures only does not build", noMap, false, units{{"old", ""}: false, {"sub", "test_add"}: false}, "todd-error", "try the edit again"},
		{"the name in a package that does not build", noMap, false, units{{".", "test_add"}: true, {"one", ""}: false}, "todd-error", "try the edit again"},
		{"a test of another name broke", noMap, false, units{{".", "test_add"}: true, {"sub", "test_sub"}: false}, "breaks-passing-test", "test_sub passed before"},
		{"a test of another name broke with it", noMap, false, units{{".", "test_add"}: true, {"sub", ""}: false}, "breaks-passing-test", "test_sub passed before"},
		{"only the changed test fails", noMap, false, units{{".", "test_add"}: false, {"sub", "test_sub"}: true}, "", ""},
		{"the changed test and an old failure", noMap, false, units{{".", "test_add"}: false, {"sub", "test_old"}: false}, "", ""},
		{"the changed test beside a package that passes as a whole", noMap, false, units{{".", "test_add"}: false, {"one", ""}: true}, "", ""},
		{"only the changed test's package does not build", noMap, false, units{{".", ""}: false, {"sub", "test_sub"}: true}, "", ""},
		{"an old failure beside a package that does not build", noMap, false, units{{".", ""}: false, {"sub", "test_old"}: false}, "", ""},
		{"the map run has no problem", toy.Toy{}, false, units{{".", "test_add"}: true, {"sub", "test_add"}: false}, "breaks-passing-test", "test_add passed before"},
		{"the map tells the changed test", toy.Toy{}, false, units{{".", "test_add"}: false, {"sub", "test_add"}: true}, "", ""},
		{"a checkpoint", noMap, true, units{{".", "test_add"}: true, {"sub", "test_add"}: false}, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":         "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy":    ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
				"old/old_test.toy": "test_old() {\n\tfalse\n}\n",
				"one/one_test.toy": "test_add() {\n\t:\n}\n",
				"sub/sub_test.toy": "test_add() {\n\t:\n}\ntest_sub() {\n\t:\n}\ntest_old() {\n\tfalse\n}\n",
			})
			if err := base.Skipped(git.Adapter{}, tc.l, root); err != nil {
				t.Fatal(err)
			}
			files := map[string]string{"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 4)\" = 6 ]\n}\n"}
			after := judge.State{Result: lang.Red, Units: tc.units}
			c := skipBaseConfig()
			if !tc.checkpoint {
				c = runner.ForEdit(git.Adapter{}, c, tc.l, root)
			}

			v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, tc.l, c, root, files, after)

			if ok != (tc.cause != "") || v.Cause != tc.cause || !strings.Contains(v.Reason, tc.reason) {
				t.Errorf("got %+v, %v; want %q with %q", v, ok, tc.cause, tc.reason)
			}
		})
	}
}
