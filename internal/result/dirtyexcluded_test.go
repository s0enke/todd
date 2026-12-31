package result

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// allLogged is toy whose plain run of every test writes the file log.
type allLogged struct {
	toy.Toy
	log string
}

func (k allLogged) TestCommand(limit time.Duration) []string {
	return append([]string{"sh", "-c", `echo all >> "$1"; shift; exec "$@"`, "sh", k.log}, k.Toy.TestCommand(limit)...)
}

// An edit takes the only test file of a dir out of the build (#2201): no
// file names the package, so it does not run, and its tests gave no result.
// All tests then say whether the project has any. An edit that asks for no
// test, or whose tests gave a result, still runs no other test (#194).
func TestStateOfChangedTestsNoBuildHas(t *testing.T) {
	const (
		ignore = "#toy:build ignore\n"
		zero   = "test_zero() {\n\t[ \"$(add 0 0)\" = 0 ]\n}\n"
		checks = ". ./calc.toy\n" + zero
	)
	excluded := map[string]string{"checks/checks_test.toy": ignore + checks}
	alone := map[string]string{"calc.toy": toyCalc, "checks/checks_test.toy": checks}
	beside := map[string]string{"calc.toy": toyCalc, "checks/checks_test.toy": checks, "calc_test.toy": toyTest}
	for _, c := range []struct {
		name          string
		project, edit map[string]string
		affected      bool
		want          lang.Result
		cause         string
		all           bool
	}{
		{"the only tests of the project", alone, excluded, false, lang.Amber, "zero-tests", true},
		{"the only tests, as from red", alone, excluded, true, lang.Amber, "zero-tests", true},
		{"others are left", beside, excluded, false, lang.Green, "", true},
		{"others are affected", beside, map[string]string{"checks/checks_test.toy": ignore + checks, "calc.toy": toySwap}, false, lang.Green, "", false},
		{"no test changed", beside, map[string]string{"gen/gen.toy": ignore + "gen() {\n\t:\n}\n"}, false, lang.Green, "", false},
		{"a test is removed, and unused code is new", map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTest + zero}, map[string]string{"calc.toy": toyCalc + "one() {\n\techo 1\n}\n", "calc_test.toy": toyTest}, false, lang.Green, "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, c.project)
			base.Of(git.Adapter{}, toy.Toy{}, root)
			if s, problem := BeforeOf(runwire.Kept, git.Adapter{}, toy.Toy{}, config(), root, nil); problem != "" || s.Result != lang.Green {
				t.Fatalf("before: %+v, problem %q", s, problem)
			}
			l := allLogged{log: filepath.Join(t.TempDir(), "all")}

			s, problem := State(runwire.Kept, git.Adapter{}, l, config(), root, c.edit, c.affected)

			_, err := os.Stat(l.log)
			if problem != "" || s.Result != c.want || s.Cause != c.cause || (err == nil) != c.all {
				t.Errorf("got %v %q, problem %q, the log of all tests: %v; want %v %q, all tests: %v", s.Result, s.Cause, problem, err, c.want, c.cause, c.all)
			}
		})
	}
}
