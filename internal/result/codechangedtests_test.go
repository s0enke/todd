package result

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The code-changed tests are each test of a test file whose code differs
// from the base's, by file (#1917): on disk or in the edit, an unchanged
// test beside a changed one too. A comment line changes no test (Q85,
// #1542), and a production file has none.
func TestCodeChangedTests(t *testing.T) {
	const changed = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n"
	for _, tc := range []struct {
		name        string
		disk, files map[string]string
		want        map[string][]string
	}{
		{"a comment line", nil, map[string]string{"calc_test.toy": "# note\n" + toyTest}, nil},
		{"a changed test", nil, map[string]string{"calc_test.toy": toyMore}, map[string][]string{"calc_test.toy": {"test_add", "test_more"}}},
		{"a new file", nil, map[string]string{"new_test.toy": "test_new() {\n\t:\n}\n"}, map[string][]string{"new_test.toy": {"test_new"}}},
		{"a body changed on disk", map[string]string{"calc_test.toy": changed}, nil, map[string][]string{"calc_test.toy": {"test_add"}}},
		{"the edit's content, not the disk's", map[string]string{"calc_test.toy": changed}, map[string]string{"calc_test.toy": toyMore}, map[string][]string{"calc_test.toy": {"test_add", "test_more"}}},
		{"a production file", nil, map[string]string{"calc.toy": changed}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // the user cache on macOS
			root, _ := toyProject(t)
			for f, content := range tc.disk {
				fixture.WriteFile(t, filepath.Join(root, f), content)
			}

			got := CodeChangedTests(git.Adapter{}, toy.Toy{}, root, cycle.Rev("HEAD"), tc.files)

			for _, tests := range got {
				slices.Sort(tests)
			}
			if !maps.EqualFunc(got, tc.want, slices.Equal) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
