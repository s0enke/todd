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

// A package that the map does not list has lost its units to a run that broke
// off, or its tests are deleted (#2128). The tree tells the two apart: the
// place that the last green had for the package is its dir or its test file.
func TestBoundSelectionDropsTheLeftOutUnitsOfADeletedPackage(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":             boundAdd,
		"far/far_test.toy":     "test_far() {\n\ttrue\n}\n",
		"bare/notes.txt":       "no test is left here\n",
		"bare/sub_test.toy/in": "a dir with the name of a test file\n",
	})
	for _, tc := range []struct {
		name  string
		place map[string]string
		want  []string
	}{
		{"its dir has a test file", map[string]string{"far": "far"}, []string{"test_far"}},
		{"its test file is there", map[string]string{"far": "far/far_test.toy"}, []string{"test_far"}},
		{"its dir is gone", map[string]string{"far": "gone"}, []string{}},
		{"its dir has no test file", map[string]string{"far": "bare"}, []string{}},
		{"its test file is gone", map[string]string{"far": "far/gone_test.toy"}, []string{}},
		{"its place is unknown", nil, []string{"test_far"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			port := &testruntest.Maps{A: testrun.MapA{Map: boundMap(boundUnit("test_add", 1, 3))}}
			f := SelectionFacts{Passing: []lang.UnitID{}, LeftOut: []lang.UnitID{{"far", "test_far"}}, LeftOutIn: tc.place}

			got := BoundSelection(port, toy.Toy{}, runner.Config{}, root, nil, f).For(".", nil)

			if got.Tests == nil || !slices.Equal(got.Tests, tc.want) {
				t.Errorf("tests %#v, want %q", got.Tests, tc.want)
			}
		})
	}
}
