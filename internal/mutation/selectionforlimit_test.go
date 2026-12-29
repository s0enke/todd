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

// The choice's limit is the chosen tests' limit by their map times, not the
// whole package's (#1066, #1330): test_add's subtests (1 s each) ran add,
// test_sub (3 s) did not.
func TestSelectionForLimitsByTheChosenTests(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add/a", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: ".", Test: "test_add/b", Elapsed: time.Second},
		{Package: ".", Test: "test_sub", Elapsed: 3 * time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{})

	if got, want := s.For(".", []string{"add"}).Limit, runner.Limit(2*time.Second); got != want {
		t.Errorf("limit %s, want test_add's %s", got, want)
	}
}
