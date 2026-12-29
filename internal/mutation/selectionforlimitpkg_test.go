package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A test of the same name in a package the run cannot run does not stretch
// the limit (#1066, #1330): other's test_add (5 s) never runs the mutant.
func TestSelectionForLimitsByTheRunnableTests(t *testing.T) {
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": add, "other/calc.toy": add})
	cov := lang.CoverageMap{Packages: map[string]string{".": ".", "other": "other"}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: "other", Test: "test_add", Elapsed: 5 * time.Second, Ran: []lang.Block{{File: "other/calc.toy", From: 1, To: 3}}},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{})

	if got, want := s.For(".", []string{"add"}).Limit, runner.Limit(time.Second); got != want {
		t.Errorf("limit %s, want the package's own test_add's %s", got, want)
	}
}
