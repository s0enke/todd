package check

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// skipUntold is toy whose runs print no record for a test that calls
// toy_skip: the test has no result, as a skipped test in Go.
type skipUntold struct{ toy.Toy }

func (k skipUntold) WithTestPackages(dirs []string) lang.Language {
	return skipUntold{k.Toy.WithTestPackages(dirs).(toy.Toy)}
}

func (k skipUntold) TestCommand(limit time.Duration) []string {
	return untold(k.Toy.TestCommand(limit))
}

func (k skipUntold) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return untold(k.Toy.UnitsCommand(limit, units))
}

func (k skipUntold) NamedTestsCommand(limit time.Duration, tests []string) []string {
	return untold(k.Toy.NamedTestsCommand(limit, tests))
}

func (k skipUntold) Units(limit time.Duration, only []lang.Unit) *lang.Analysis {
	a := k.Toy.Units(limit, only)
	a.Argv = untold(a.Argv)
	return a
}

// untold is argv with toy's runner changed: toy_skip notes the skip, and the
// runner then goes on to the next test before it prints a record.
func untold(argv []string) []string {
	edit := strings.NewReplacer(
		"toy_skip() {", `toy_skip() { : > "$toy_tmp/skipped";`,
		"${toy_log:+traced}", `[ -e "$toy_tmp/skipped" ] && { rm -f "$toy_tmp/skipped"; continue; }`+"\n${toy_log:+traced}",
	)
	var out []string
	for _, arg := range argv {
		out = append(out, edit.Replace(arg))
	}
	return out
}

// At a red start, an edit that makes a passing test skip gives that test no
// result: it is allowed red (#2411). The record stays at the start, so the fix
// of the failing test, which is green, is denied test-weakened for that loss
// (#1703).
func TestFixOfARedStartIsDeniedForATestThatNowSkips(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	passing := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	wrong := ". ./zero.toy\ntest_zero() {\n\t[ \"$(zero)\" = 1 ]\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"zero.toy":      "zero() {\n\techo 0\n}\n",
		"calc_test.toy": passing,
		"zero_test.toy": wrong,
	})
	l := skipUntold{}
	makeStart(t, git.Adapter{}, l, root)
	before, _ := base.Load(root)
	c := runner.LoadConfig()
	c.MutantsOff = false // whatever TODD_MUTANTS says here: the step needs mutants
	skips := strings.Replace(passing, "test_add() {\n", "test_add() {\n\ttoy_skip\n", 1)
	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, l, c, root, "calc_test.toy", skips)
	if got.Verdict != "allow" || got.Cause != "red" {
		t.Fatalf("got %s %q (reason %q), want allow red", got.Verdict, got.Cause, got.Reason)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), skips)

	got = Check(runwire.Broker, runwire.Kept, git.Adapter{}, l, c, root, "zero_test.toy", strings.Replace(wrong, "= 1", "= 0", 1))

	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %s %q (reason %q), want deny test-weakened", got.Verdict, got.Cause, got.Reason)
	}
	if now, _ := base.Load(root); !reflect.DeepEqual(now, before) {
		t.Errorf("the record moved to %+v, want it stayed", now)
	}
}
