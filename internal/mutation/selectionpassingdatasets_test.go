package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// Passing names units as the map does, data sets included (#1330, roborev
// 877): the data set test_add/x ran add, so add's run is it alone, by its
// map time, and not test_sub/y, which ran only sub and is slow.
func TestSelectionForPassingDataSets(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "# calc\nadd() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"})
	add := lang.Unit{Package: ".", Test: "test_add/x", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 2, To: 4}}}
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		add,
		{Package: ".", Test: "test_sub/y", Elapsed: 100 * time.Second, Ran: []lang.Block{{File: "calc.toy", From: 5, To: 7}}},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{Passing: []lang.UnitID{{".", "test_add/x"}, {".", "test_sub/y"}}})

	got := s.For(".", []string{"add"})

	if !slices.Equal(got.Tests, []string{"test_add/x"}) || got.Whole != "" || got.Limit != runner.UnitsLimit(runner.Config{}, []lang.Unit{add}).UnitTimeout {
		t.Errorf("choice %+v, want only test_add/x by its map time", got)
	}
}

// Passing that names a test whose data sets the map knows passes them all:
// test_add passes, and its data set test_add/x ran add.
func TestSelectionForPassingParentOfDataSets(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "# calc\nadd() {\n\techo $(($1 + $2))\n}\n"})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add/x", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 2, To: 4}}},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{Passing: []lang.UnitID{{".", "test_add"}}})

	if got := s.For(".", []string{"add"}); !slices.Equal(got.Tests, []string{"test_add"}) || got.Whole != "" {
		t.Errorf("choice %+v, want test_add", got)
	}
}
