package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// Only a tree without a map of its own, as one that does not build, is chosen
// for by the last green's map (#2128).
func TestBoundSelectionChoosesByTheLastGreensMapOnlyWithoutItsOwn(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": boundAdd + "sub() {\n\techo $(($1 - $2))\n}\n"})
	green := boundMap(boundUnit("test_add", 1, 3), boundUnit("test_sub", 4, 6))
	for _, tc := range []struct {
		name string
		a    testrun.MapA
		want []string
	}{
		{"no map", testrun.MapA{Problem: "the coverage run failed (exit 1)"}, []string{"test_add"}},
		{"a map of its own", testrun.MapA{Map: boundMap(boundUnit("test_add", 4, 6), boundUnit("test_sub", 1, 3))}, []string{"test_sub"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := SelectionFacts{Passing: []lang.UnitID{{".", "test_add"}, {".", "test_sub"}}, LastGreen: green}

			got := BoundSelection(&testruntest.Maps{A: tc.a}, toy.Toy{}, runner.Config{}, root, nil, f).For(".", []string{"add"})

			if !slices.Equal(got.Tests, tc.want) {
				t.Errorf("choice %+v, want the tests %q", got, tc.want)
			}
		})
	}
}
