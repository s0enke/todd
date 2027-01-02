package todd_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
)

// The check after a wide denied edit runs only what its own edit asks for,
// the coverage map refresh included (#1769, Q140): the refresh starts from
// the denied edit's proven map where the nearest kept map leaves every test
// stale.
func TestRetryOfAWideEditRefreshesTheMapFromTheProvenOne(t *testing.T) {
	t.Parallel()
	const calc = "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\nmul() {\n\techo $(($1 * $2))\n}\n"
	const calcTest = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 5 3)\" = 2 ]\n}\ntest_mul() {\n\t[ \"$(mul 2 3)\" = 6 ]\n}\n"
	const wide = "add() {\n\techo $(($2 + $1))\n}\nsub() {\n\techo $((0 - $2 + $1))\n}\nmul() {\n\techo $(($2 + $1))\n}\n"
	fixed := strings.Replace(wide, "mul() {\n\techo $(($2 + $1))", "mul() {\n\techo $(($2 * $1))", 1)
	dir := toyFixture(t, map[string]string{"calc.toy": calc, "calc_test.toy": calcTest})
	toyCheckHeard(t, dir, "calc.toy", wide)

	got, heard := toyCheckHeard(t, dir, "calc.toy", fixed)

	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (%s), want allow refactor", got.Verdict, got.Cause, got.Reason)
	}
	var picked []string
	for _, e := range eventsOf[domainevent.MapRefreshed](heard) {
		picked = append(picked, e.Picked)
	}
	var units []int
	for _, e := range eventsOf[domainevent.CoverageMapRan](heard) {
		units = append(units, e.Units)
	}
	if !slices.Equal(picked, []string{"proven"}) || !slices.Equal(units, []int{1}) {
		t.Errorf("the refresh picked %q, coverage runs of %v units; want proven and one run of 1", picked, units)
	}
}
