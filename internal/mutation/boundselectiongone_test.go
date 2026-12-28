package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A test that the edit deletes or renames is not named in a run on the tree
// with the edit (#2127): it would have no result there. The parser says which
// tests the content has. A test that it has and the map lacks is named
// (#1903).
func TestBoundSelectionLeavesOutTheTestsTheContentLacks(t *testing.T) {
	const old = "test_add() {\n\tadd 2 3\n}\ntest_two() {\n\tadd 1 1\n}\n"
	for _, tc := range []struct {
		name, old, content string
		want               []string
	}{
		{"deleted", old, "test_add() {\n\tadd 2 3\n}\n", []string{"test_add"}},
		{"renamed, and the map lacks the new name", old, "test_add() {\n\tadd 2 3\n}\ntest_both() {\n\tadd 1 1\n}\n", []string{"test_add", "test_both"}},
		{"changed, and the map lacks it", old, "test_add() {\n\tadd 2 3\n}\ntest_two() {\n\tadd 1 2\n}\n", []string{"test_add", "test_two"}},
		{"deleted with the declaration it names", old + "test_near() {\n\tadd $near 1\n}\nnear=1\n", old, []string{"test_add"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{"calc.toy": boundAdd, "calc_test.toy": tc.old})
			port := &testruntest.Maps{A: testrun.MapA{Map: boundMap(boundUnit("test_add", 1, 3))}}

			got := BoundSelection(port, toy.Toy{}, runner.Config{}, root, map[string]string{"calc_test.toy": tc.content}, SelectionFacts{File: "calc_test.toy", Content: tc.content}).For(".", []string{"add"})

			if !slices.Equal(got.Tests, tc.want) {
				t.Errorf("choice %+v, want the tests %q", got, tc.want)
			}
		})
	}
}

// The run's files count by their clean paths, as the map names files: a key
// that is not clean holds the edit, and the lines of its file, all the same
// (#2127).
func TestBoundSelectionFindsTheRunsFilesByTheirCleanPaths(t *testing.T) {
	sub := "sub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": boundAdd + sub, "calc_test.toy": boundTests})
	port := &testruntest.Maps{A: testrun.MapA{Map: boundMap(boundUnit("test_add", 4, 6), boundUnit("test_sub", 1, 3))}}

	got := BoundSelection(port, toy.Toy{}, runner.Config{}, root, map[string]string{"./calc.toy": sub + boundAdd, "./calc_test.toy": boundEdit}, SelectionFacts{File: "calc_test.toy", Content: boundEdit}).For(".", []string{"add"})

	if want := []string{"test_add", "test_new", "test_two"}; !slices.Equal(got.Tests, want) {
		t.Errorf("choice %+v, want the tests %q", got, want)
	}
}
