package result

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
)

// A test changed since the map was made may read other files now: when a
// data file changed, the next test edit of another file runs it too (#1528),
// also if the map names another test as that file's reader. With no data file
// changed, the edit runs only its own tests.
func TestStateRunsATestChangedSinceTheMapForAChangedDataFile(t *testing.T) {
	for _, tc := range []struct {
		name   string
		data   string // of data/b.txt, 4 at HEAD
		result lang.Result
		units  map[lang.UnitID]bool
	}{
		{"data changed", "5\n", lang.Red, map[lang.UnitID]bool{{".", "test_edited"}: true, {".", "test_reader"}: false, {".", "test_other"}: true}},
		{"no data changed", "4\n", lang.Green, map[lang.UnitID]bool{{".", "test_edited"}: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_CACHE_HOME", home)
			files := map[string]string{
				"edited_test.toy": "test_edited() {\n\t[ 1 = 1 ]\n}\n",
				"reader_test.toy": "test_reader() {\n\t[ \"$(cat data/a.txt)\" = 4 ]\n}\ntest_other() {\n\tcat data/b.txt\n}\n",
				"data/a.txt":      "4\n",
				"data/b.txt":      "4\n",
			}
			tree := t.TempDir() // the map's files, as a shadow copy has them: no .git
			for f, content := range files {
				fixture.WriteFile(t, filepath.Join(tree, f), content)
			}
			files["reader_test.toy"] = "test_reader() {\n\t[ \"$(cat data/b.txt)\" = 4 ]\n}\ntest_other() {\n\tcat data/b.txt\n}\n"
			root := fixture.Committed(t, files)
			head, err := staleness.Scan(git.Adapter{}, tree, toy.Toy{})
			if err == nil {
				err = runwire.Kept.SaveHead(root, covermap.Taken{Tree: head, Map: lang.CoverageMap{
					Units: []lang.Unit{
						{Package: ".", Test: "test_edited", Read: &lang.Reads{}},
						{Package: ".", Test: "test_reader", Read: &lang.Reads{Files: []string{"data/a.txt"}}},
						{Package: ".", Test: "test_other", Read: &lang.Reads{Files: []string{"data/b.txt"}}},
					},
					Packages: map[string]string{".": "."},
				}})
			}
			if err != nil {
				t.Fatal(err)
			}
			fixture.WriteFile(t, filepath.Join(root, "data/b.txt"), tc.data)

			s, problem := State(runwire.Kept, git.Adapter{}, toy.Toy{}, config(), root, map[string]string{"edited_test.toy": "test_edited() {\n\t[ 2 = 2 ]\n}\n"}, false)

			if problem != "" || s.Result != tc.result || !maps.Equal(s.Units, tc.units) {
				t.Errorf("got %v %v, %q; want %v %v", s.Result, s.Units, problem, tc.result, tc.units)
			}
		})
	}
}
