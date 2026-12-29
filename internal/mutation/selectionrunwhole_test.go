package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A choice of the whole package runs the selection's language itself, with
// no test list (#1362).
func TestSelectionRunOfTheWholePackageIsTheLanguage(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	s := BoundSelection(testruntest.MapOf(lang.CoverageMap{}), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{})

	if got := s.run(".", []string{"add"}); got != (toy.Toy{}) {
		t.Errorf("run is %#v, want the language", got)
	}
}
