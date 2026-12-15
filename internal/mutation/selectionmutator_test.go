package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// selectionSeen is toy, keeping the tests and limit its mutation run gets.
type selectionSeen struct {
	toy.Toy
	tests *[]string
	limit *time.Duration
}

func (l selectionSeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*l.tests, *l.limit = tests, limit
	return l.Toy.TestsMutation(dir, funcs, tests, limit)
}

// A selection's mutator runs each package's mutants against its choice's
// tests under its limit, and carries the map for pass one's per-mutant plan
// (#1094, #1330).
func TestSelectionMutatorRunsTheChoice(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
	}}
	var tests []string
	var limit time.Duration
	m := NewSelection(selectionSeen{tests: &tests, limit: &limit}, runner.Config{}, root, SelectionFacts{Map: cov}).Mutator()

	m.Mutation(".", []string{"add"})

	if !slices.Equal(tests, []string{"test_add"}) || limit != runner.Limit(time.Second) {
		t.Errorf("run of %q under %s, want test_add under %s", tests, limit, runner.Limit(time.Second))
	}
	if cr, ok := pickedFor(m, ".", []string{"add"}).(coveredRun); !ok || len(cr.CoverageMap().Units) != 2 {
		t.Errorf("picked %#v, want it to carry the map", pickedFor(m, ".", []string{"add"}))
	}
}
