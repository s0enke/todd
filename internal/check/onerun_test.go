package check

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// counting is toy that counts its coverage map runs and its runs of some
// units.
type counting struct {
	toy.Toy
	maps, units *int
}

func (k counting) Units(limit time.Duration, only []lang.Unit) *lang.Analysis {
	*k.maps++
	return k.Toy.Units(limit, only)
}

func (k counting) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	*k.units++
	return k.Toy.UnitsCommand(limit, units)
}

// FirstFailureCommand makes counting a lang.FailFast, as Go is: its runs
// are toy's runs of the units.
func (k counting) FirstFailureCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	*k.units++
	return k.Toy.UnitsCommand(limit, units)
}

// A production edit on a green tree runs its affected tests once, in the
// coverage run that also gives the map (Q91, #548): no run of them on
// their own, and the map the check reads after it runs nothing. The other
// map run is the clean tree's, before the edit.
func TestGreenProdEditRunsTestsOnce(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	var maps, units int

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, counting{maps: &maps, units: &units}, runner.LoadConfig(), root, "calc.toy", "add() {\n\techo $(($2 + $1))\n}\n")

	if got.Verdict != "allow" || got.Cause != "refactor" || maps != 2 || units != 0 {
		t.Errorf("got %s %q (%s), %d map runs, %d unit runs; want allow refactor, 2 map runs, none of units", got.Verdict, got.Cause, got.Reason, maps, units)
	}
}

// brokenAfter is toy whose coverage map runs fail after the first.
type brokenAfter struct {
	toy.Toy
	maps *int
}

func (k brokenAfter) Units(limit time.Duration, only []lang.Unit) *lang.Analysis {
	if *k.maps++; *k.maps > 1 {
		return &lang.Analysis{Argv: []string{"false"}}
	}
	return k.Toy.Units(limit, only)
}

// The one run of a production edit on a green tree that fails is todd's
// error, never a verdict.
func TestGreenProdEditRunFails(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	var maps int

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, brokenAfter{maps: &maps}, runner.LoadConfig(), root, "calc.toy", "add() {\n\techo $(($2 + $1))\n}\n")

	if got.Verdict != "deny" || got.Cause != "todd-error" || maps != 2 {
		t.Errorf("got %s %q (%s) after %d map runs; want deny todd-error after 2", got.Verdict, got.Cause, got.Reason, maps)
	}
}
