package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A selection whose map failed to load chooses the whole package for that
// reason (#1326, #1330): an empty map is no sign that no unit ran funcs.
func TestSelectionForNamesTheMapProblem(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	s := BoundSelection(&testruntest.Maps{A: testrun.MapA{Problem: "the coverage run failed (exit 1)"}}, toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{})

	if got := s.For(".", []string{"add"}); got.Whole != "no map: the coverage run failed (exit 1)" || got.Tests != nil {
		t.Errorf("choice %+v, want the whole package for no map: the coverage run failed (exit 1)", got)
	}
}
