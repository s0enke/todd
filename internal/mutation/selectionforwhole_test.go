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

// When no unit of the map ran funcs, the choice is the whole package, and
// it says why (#1330): the run falls back to every test, so it must not be
// silent.
func TestSelectionForNamesWhyTheWholePackageRuns(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{})

	if got := s.For(".", []string{"add"}); got.Whole != "no unit ran funcs" || got.Tests != nil {
		t.Errorf("got %+v, want the whole package because no unit ran funcs", got)
	}
}
