package check

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// counting is Go that counts its coverage map runs and its runs of some
// units.
type counting struct {
	golang.Go
	maps, units *int
}

func (k counting) Units(limit time.Duration, only []lang.Unit) *lang.Analysis {
	*k.maps++
	return k.Go.Units(limit, only)
}

func (k counting) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	*k.units++
	return k.Go.UnitsCommand(limit, units)
}

func (k counting) FirstFailureCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	*k.units++
	return k.Go.FirstFailureCommand(limit, units)
}

// A production edit on a green tree runs its affected tests once, in the
// coverage run that also gives the map (Q91, #548): no run of them on
// their own, and the map the check reads after it runs nothing. The other
// map run is the clean tree's, before the edit.
func TestGreenProdEditRunsTestsOnce(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	var maps, units int

	got := Check(counting{maps: &maps, units: &units}, runner.LoadConfig(), root, "calc.go", "package calc\n\nfunc Add(a, b int) int {\n\treturn b + a\n}\n")

	if got.Verdict != "allow" || got.Cause != "refactor" || maps != 2 || units != 0 {
		t.Errorf("got %s %q (%s), %d map runs, %d unit runs; want allow refactor, 2 map runs, none of units", got.Verdict, got.Cause, got.Reason, maps, units)
	}
}

// brokenAfter is Go whose coverage map runs fail after the first.
type brokenAfter struct {
	golang.Go
	maps *int
}

func (k brokenAfter) Units(limit time.Duration, only []lang.Unit) *lang.Analysis {
	if *k.maps++; *k.maps > 1 {
		return &lang.Analysis{Argv: []string{"false"}}
	}
	return k.Go.Units(limit, only)
}

// The one run of a production edit on a green tree that fails is todd's
// error, never a verdict.
func TestGreenProdEditRunFails(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	var maps int

	got := Check(brokenAfter{maps: &maps}, runner.LoadConfig(), root, "calc.go", "package calc\n\nfunc Add(a, b int) int {\n\treturn b + a\n}\n")

	if got.Verdict != "deny" || got.Cause != "todd-error" || maps != 2 {
		t.Errorf("got %s %q (%s) after %d map runs; want deny todd-error after 2", got.Verdict, got.Cause, got.Reason, maps)
	}
}
