package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// testsMapped is false only if the edit changes the content of a test file
// in the reach, or adds one (#1391). The tree of the map does not count.
func TestTestsMappedUnlessTheEditChangesATestOfTheReach(t *testing.T) {
	const test = "test_one() {\n\t:\n}\n"
	root := fixture.Committed(t, map[string]string{"calc/calc_test.toy": test, "calc/calc.toy": "one() {\n\t:\n}\n", "other/other_test.toy": test})
	for _, tc := range []struct {
		name, file, content string
		want                bool
	}{
		{"no edit", "", "", true},
		{"a test of the reach, as it was", "calc/calc_test.toy", test, true},
		{"a test of the reach, changed", "calc/calc_test.toy", test + "# more\n", false},
		{"a new test file in the reach", "calc/more_test.toy", test, false},
		{"a new, empty test file in the reach", "calc/more_test.toy", "", false},
		{"a test outside the reach", "other/other_test.toy", test + "# more\n", true},
		{"production code in the reach", "calc/calc.toy", "one() {\n\techo 1\n}\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := BoundSelection(testruntest.MapOf(lang.CoverageMap{}), toy.Toy{}, runner.Config{}, root, map[string]string{tc.file: tc.content}, SelectionFacts{File: tc.file, Content: tc.content})
			if got := s.testsMapped(map[string]bool{"calc": true}); got != tc.want {
				t.Errorf("testsMapped is %v, want %v", got, tc.want)
			}
		})
	}
}
