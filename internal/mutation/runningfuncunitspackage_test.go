package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// packageSeen is toy, keeping the tests its mutation run gets.
type packageSeen struct {
	toy.Toy
	tests *[]string
}

func (l packageSeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*l.tests = tests
	return l.Toy.TestsMutation(dir, funcs, tests, limit)
}

// A unit is package and name (#1319, roborev 800): the map knows another
// package's test_new, not this one's, so this one runs as unknown.
func TestRunningFuncUnitsKnowsAUnitByItsPackage(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": ".", "other": "other"}, Units: []lang.Unit{
		{Package: "other", Test: "test_new", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
	}}
	var tests []string
	l := RunningFuncUnits(packageSeen{tests: &tests}, root, []lang.UnitID{{".", "test_new"}}, cov, 15*time.Minute)

	l.Mutation(".", []string{"add"})

	if want := []string{"test_new"}; !slices.Equal(tests, want) {
		t.Errorf("tests %q, want %q", tests, want)
	}
}
