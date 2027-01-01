package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A whole-package choice is told as a TestsSelected event with the package
// and why (#1330): no fallback to every test is silent. A chosen set of
// tests tells nothing.
func TestSelectionForLogsAWholePackageChoice(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
	}}
	var heard domaineventtest.Memory
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{Exec: runner.Exec{Events: &heard}}, root, nil, SelectionFacts{})

	s.For(".", []string{"sub"})
	s.For(".", []string{"add"})

	got := eventsOf[domainevent.TestsSelected](&heard)
	if len(got) != 1 || got[0].Package != "." || got[0].Whole != "no unit ran funcs" {
		t.Errorf("TestsSelected events %+v, want one: package \".\", whole \"no unit ran funcs\"", got)
	}
}
