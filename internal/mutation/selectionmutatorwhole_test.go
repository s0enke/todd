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

// A whole-package choice of every test runs the package's own mutation run
// (#1330): no list of tests to pass on, and For has logged why.
func TestSelectionMutatorRunsTheWholePackage(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
	}}
	tests := []string{"unasked"}
	var limit time.Duration
	m := NewSelection(selectionSeen{tests: &tests, limit: &limit}, runner.Config{}, root, SelectionFacts{Map: cov}).Mutator()

	argv, _ := m.Mutation(".", []string{"add"})

	if want, _ := (toy.Toy{}).Mutation(".", []string{"add"}); !slices.Equal(argv, want) || !slices.Equal(tests, []string{"unasked"}) {
		t.Errorf("argv %q, tests %q; want the package's own run %q", argv, tests, want)
	}
}
