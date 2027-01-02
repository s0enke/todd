package check

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// skipUntold is toy that gives a skipped test no result, as Go does: the run
// counts it, so it stays green, and no unit result names it. skips says
// whether test_add skips in the tree now.
type skipUntold struct {
	toy.Toy
	skips *bool
}

func (k skipUntold) WithTestPackages(dirs []string) lang.Language {
	return skipUntold{k.Toy.WithTestPackages(dirs).(toy.Toy), k.skips}
}

func (k skipUntold) UnitResults(stdout []byte) map[lang.UnitID]bool {
	results := k.Toy.UnitResults(stdout)
	if *k.skips {
		delete(results, lang.UnitID{".", "test_add"})
	}
	return results
}

// ParseUnits leaves out test_add if it ran no line of calc.toy: it skipped.
func (k skipUntold) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m, err := k.Toy.ParseUnits(stdout)
	m.Units = slices.DeleteFunc(m.Units, func(u lang.Unit) bool {
		return u.Test == "test_add" && !slices.ContainsFunc(u.Ran, func(b lang.Block) bool { return b.File == "calc.toy" })
	})
	return m, err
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
	l := skipUntold{skips: new(bool)}
	makeStart(t, git.Adapter{}, l, root)
	before, _ := base.Load(root)
	c := runner.LoadConfig()
	c.MutantsOff = false // whatever TODD_MUTANTS says here: the step needs mutants
	*l.skips = true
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
