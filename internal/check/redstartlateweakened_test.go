package check

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// At a red start, an edit that changes only a declaration can make a passing
// test check nothing: it is allowed red (#2411). The record stays at the start,
// so the fix of the failing test, which is green, is denied test-weakened for
// that loss (#1703).
func TestFixOfARedStartIsDeniedForATestThatADeclarationWeakened(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	guarded := ". ./calc.toy\nchecks=yes\ntest_add() {\n\t[ \"$checks\" = no ] || [ \"$(add 2 3)\" = 5 ]\n}\n"
	wrong := ". ./zero.toy\ntest_zero() {\n\t[ \"$(zero)\" = 1 ]\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"zero.toy":      "zero() {\n\techo 0\n}\n",
		"calc_test.toy": guarded,
		"zero_test.toy": wrong,
	})
	makeStart(t, git.Adapter{}, toy.Toy{}, root)
	before, _ := base.Load(root)
	c := runner.LoadConfig()
	c.MutantsOff = false // whatever TODD_MUTANTS says here: the step needs mutants
	weak := strings.Replace(guarded, "checks=yes", "checks=no", 1)
	if got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", weak); got.Verdict != "allow" || got.Cause != "red" {
		t.Fatalf("got %s %q (reason %q), want allow red", got.Verdict, got.Cause, got.Reason)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), weak)

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "zero_test.toy", strings.Replace(wrong, "= 1", "= 0", 1))

	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %s %q (reason %q), want deny test-weakened", got.Verdict, got.Cause, got.Reason)
	}
	if now, _ := base.Load(root); !reflect.DeepEqual(now, before) {
		t.Errorf("the record moved to %+v, want it stayed", now)
	}
}
