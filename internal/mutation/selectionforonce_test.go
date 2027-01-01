package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A selection chooses for a package's functions once (#1362): SetBy asks
// For for each run and for the pass-one helper, and a whole-package choice
// is told once.
func TestSelectionForChoosesOnce(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	var heard domaineventtest.Memory
	s := BoundSelection(testruntest.MapOf(lang.CoverageMap{}), toy.Toy{}, runner.Config{Exec: runner.Exec{Events: &heard}}, root, nil, SelectionFacts{})

	s.For(".", []string{"add"})
	s.For(".", []string{"add"})

	if got := eventsOf[domainevent.TestsSelected](&heard); len(got) != 1 {
		t.Errorf("TestsSelected events %+v, want one", got)
	}
}
