package mutation

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A package that the map does not list has lost its units to a run that broke
// off, or its tests are deleted (#2128). Its passing units are named only for
// the packages that may run them by its place at the last green, so a deleted
// test is not named for another package.
func TestBoundSelectionPlacesAPackageThatItsMapLacks(t *testing.T) {
	own := map[string]string{".": "."}
	for _, tc := range []struct {
		name       string
		own, green map[string]string
		pkg        string
		want       []string
	}{
		{"another package", own, map[string]string{".": ".", "far": "far"}, ".", []string{}},
		{"its own place", own, map[string]string{".": ".", "far": "far"}, "far", []string{"test_far"}},
		{"no map knows its place", own, map[string]string{".": "."}, ".", []string{"test_far"}},
		{"the map of the tree knows its place too", map[string]string{".": ".", "far": "far"}, map[string]string{"far": "."}, ".", []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := maps.Clone(tc.green)
			port := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: tc.own}}}
			f := SelectionFacts{Passing: []lang.UnitID{{"far", "test_far"}}, LastGreen: lang.CoverageMap{Packages: tc.green}}

			got := BoundSelection(port, toy.Toy{}, runner.Config{}, t.TempDir(), nil, f).For(tc.pkg, nil)

			if got.Tests == nil || !slices.Equal(got.Tests, tc.want) {
				t.Errorf("tests %#v, want %q", got.Tests, tc.want)
			}
			if !maps.Equal(tc.green, before) {
				t.Errorf("the last green's packages are %v now, want %v", tc.green, before)
			}
		})
	}
}

// The place at the last green does not count as a listing by the tree's map
// (#2128): a unit that was left out stays if only the last green places its
// package, and it is named for that package alone.
func TestBoundSelectionKeepsALeftOutUnitWhosePackageOnlyTheLastGreenPlaces(t *testing.T) {
	port := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: map[string]string{".": "."}}}}
	s := BoundSelection(port, toy.Toy{}, runner.Config{}, t.TempDir(), nil, SelectionFacts{
		Passing:   []lang.UnitID{},
		LeftOut:   []lang.UnitID{{"example.com/far", "test_far"}},
		LastGreen: lang.CoverageMap{Packages: map[string]string{".": ".", "example.com/far": "far"}},
	})

	for pkg, want := range map[string][]string{"far": {"test_far"}, ".": {}} {
		if got := s.For(pkg, nil); got.Tests == nil || !slices.Equal(got.Tests, want) {
			t.Errorf("tests of %s are %#v, want %q", pkg, got.Tests, want)
		}
	}
}
