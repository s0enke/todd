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

// A run of the whole package (nil funcs) mutates every function, so every
// test runs it (#1330): test_base, which ran only a line outside every
// function, is not the run's only test, and test_add runs add's mutants.
func TestSelectionForRunsEveryTestForTheWholePackage(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "base=0\nadd() {\n\techo $(($1 + $2 + base))\n}\n"})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_base", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 1}}},
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 2, To: 4}}},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{})

	if got := s.For(".", nil); got.Tests != nil || got.Whole != "every function" {
		t.Errorf("choice %+v, want every test for every function", got)
	}
}
