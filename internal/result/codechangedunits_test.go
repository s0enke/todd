package result

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The code-changed units are the dirty units less the tests of a test file
// whose code is the same as at the base (Q85, #1542): a comment line
// changes no test. A changed test, a new file's and a file with an
// unchanged test beside a changed one still count.
func TestCodeChangedUnits(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  []lang.UnitID
	}{
		{"a comment line", map[string]string{"calc_test.toy": "# note\n" + toyTest}, nil},
		{"a changed test", map[string]string{"calc_test.toy": toyMore}, []lang.UnitID{{".", "test_add"}, {".", "test_more"}}},
		{"a new file", map[string]string{"new_test.toy": "test_new() {\n\t:\n}\n"}, []lang.UnitID{{".", "test_new"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, _ := toyProject(t)
			m := lang.CoverageMap{Packages: map[string]string{".": "."}}

			got := CodeChangedUnits(toy.Toy{}, root, cycle.Rev("HEAD"), tc.files, m)

			if slices.SortFunc(got, func(a, b lang.UnitID) int { return slices.Compare(a[:], b[:]) }); !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
