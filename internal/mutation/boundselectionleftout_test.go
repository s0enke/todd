package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A unit that the affected run left out passes as at the last green, if the
// run's tree still has it (#2128): the map of that tree says so. A data set
// and its table are the same test, as a table whose process ended early is one
// unit. A package that the map does not list may have lost its units to a run
// that broke off, so its units stay, and so do all of them without a map.
func TestBoundSelectionDropsTheLeftOutUnitsItsTreeLacks(t *testing.T) {
	root := t.TempDir()
	ran := testrun.MapA{Map: boundMap(boundUnit("test_add", 1, 3))}
	table := testrun.MapA{Map: boundMap(boundUnit("test_table/a", 1, 3))}
	for _, tc := range []struct {
		name    string
		a       testrun.MapA
		leftOut []lang.UnitID
		want    []string
	}{
		{"the tree has one of two", ran, []lang.UnitID{{".", "test_add"}, {".", "test_gone"}}, []string{"test_add"}},
		{"a data set whose table is one unit now", testrun.MapA{Map: boundMap(boundUnit("test_table", 1, 3))}, []lang.UnitID{{".", "test_table/a"}}, []string{"test_table/a"}},
		{"a data set that its table lacks", table, []lang.UnitID{{".", "test_table/a"}, {".", "test_table/b"}}, []string{"test_table/a"}},
		{"a test that is a table now", table, []lang.UnitID{{".", "test_table"}}, []string{"test_table"}},
		{"a package without a unit", testrun.MapA{Map: boundMap()}, []lang.UnitID{{".", "test_gone"}}, []string{}},
		{"a package that the map does not list", ran, []lang.UnitID{{".", "test_add"}, {"far", "test_far"}}, []string{"test_add", "test_far"}},
		{"no map", testrun.MapA{Problem: "the coverage run failed (exit 1)"}, []lang.UnitID{{".", "test_add"}, {".", "test_gone"}}, []string{"test_add", "test_gone"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := BoundSelection(&testruntest.Maps{A: tc.a}, toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{Passing: []lang.UnitID{}, LeftOut: tc.leftOut})

			got := s.For(".", nil)

			if got.Tests == nil || !slices.Equal(got.Tests, tc.want) {
				t.Errorf("tests %#v, want %q", got.Tests, tc.want)
			}
			if s.PassesNone() {
				t.Error("no unit passes; want the units that passed before the run's tree lost them to count (#1028)")
			}
		})
	}
}

// Without a passing unit and without one left out, none passes (#1028).
func TestBoundSelectionPassesNoneWithNothingLeftOut(t *testing.T) {
	port := &testruntest.Maps{A: testrun.MapA{Map: boundMap(boundUnit("test_add", 1, 3))}}
	for want, passing := range map[bool][]lang.UnitID{true: {}, false: {{".", "test_add"}}} {
		if got := BoundSelection(port, toy.Toy{}, runner.Config{}, "root", nil, SelectionFacts{Passing: passing}).PassesNone(); got != want {
			t.Errorf("passing %v: PassesNone is %v, want %v", passing, got, want)
		}
	}
}

// The units that passed after the edit ran on the run's tree, so they stay
// though the map lacks them (#2128), and the caller's list is not written to.
func TestBoundSelectionKeepsThePassingUnitsItsMapLacks(t *testing.T) {
	port := &testruntest.Maps{A: testrun.MapA{Map: boundMap(boundUnit("test_add", 1, 3))}}
	passing := append(make([]lang.UnitID, 0, 2), lang.UnitID{".", "test_late"})

	got := BoundSelection(port, toy.Toy{}, runner.Config{}, t.TempDir(), nil, SelectionFacts{Passing: passing, LeftOut: []lang.UnitID{{".", "test_add"}}}).For(".", nil)

	if want := []string{"test_late", "test_add"}; !slices.Equal(got.Tests, want) {
		t.Errorf("tests %q, want %q", got.Tests, want)
	}
	if spare := passing[:2][1]; spare != (lang.UnitID{}) {
		t.Errorf("the caller's list holds %v past its end", spare)
	}
}
