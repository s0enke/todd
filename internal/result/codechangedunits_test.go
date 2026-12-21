package result

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/toddignore"
)

// The code-changed units are the dirty units less the tests of a test file
// whose code is the same as at the base (Q85, #1542): a comment line
// changes no test. A changed test, a new file's and a file with an
// unchanged test beside a changed one still count, on disk or in the edit.
func TestCodeChangedUnits(t *testing.T) {
	for _, tc := range []struct {
		name        string
		disk, files map[string]string
		want        []lang.UnitID
	}{
		{"a comment line", nil, map[string]string{"calc_test.toy": "# note\n" + toyTest}, nil},
		{"a changed test", nil, map[string]string{"calc_test.toy": toyMore}, []lang.UnitID{{".", "test_add"}, {".", "test_more"}}},
		{"a new file", nil, map[string]string{"new_test.toy": "test_new() {\n\t:\n}\n"}, []lang.UnitID{{".", "test_new"}}},
		{
			"a body changed on disk",
			map[string]string{"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n"},
			nil,
			[]lang.UnitID{{".", "test_add"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // the user cache on macOS
			root, _ := toyProject(t)
			for f, content := range tc.disk {
				if err := os.WriteFile(filepath.Join(root, f), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			m := lang.CoverageMap{Packages: map[string]string{".": "."}}

			got := CodeChangedUnits(toddignore.VCS, toy.Toy{}, root, cycle.Rev("HEAD"), tc.files, m)

			if slices.SortFunc(got, func(a, b lang.UnitID) int { return slices.Compare(a[:], b[:]) }); !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
