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

// A data file changed outside the guard breaks a test that read it. The next
// test edit, of another file's test, runs that reader too, beside the dirty
// test and none else (#1528): the tree is not green, and the reader is not
// marked dirty.
func TestStateRunsTheReadersOfAChangedDataFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	files := map[string]string{
		"edited_test.toy": "test_edited() {\n\t[ 1 = 1 ]\n}\n",
		"reader_test.toy": "test_reader() {\n\t[ \"$(cat data/in.txt)\" = 4 ]\n}\ntest_other() {\n\t[ 3 = 3 ]\n}\n",
		"data/in.txt":     "4\n",
	}
	root := fixture.Committed(t, files)
	tree := t.TempDir() // HEAD's files, as a shadow copy has them: no .git
	for f, content := range files {
		fixture.WriteFile(t, filepath.Join(tree, f), content)
	}
	head, err := staleness.Scan(git.Adapter{}, tree, toy.Toy{})
	if err == nil {
		err = runwire.Kept.SaveHead(root, covermap.Taken{Tree: head, Map: lang.CoverageMap{
			Units: []lang.Unit{
				{Package: ".", Test: "test_edited", Read: &lang.Reads{}},
				{Package: ".", Test: "test_reader", Read: &lang.Reads{Files: []string{"data/in.txt"}}},
				{Package: ".", Test: "test_other", Read: &lang.Reads{}},
			},
			Packages: map[string]string{".": "."},
		}})
	}
	if err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "data/in.txt"), "5\n")

	s, problem := State(runwire.Kept, git.Adapter{}, toy.Toy{}, config(), root, map[string]string{"edited_test.toy": "test_edited() {\n\t[ 2 = 2 ]\n}\n"}, false)

	units := map[lang.UnitID]bool{{".", "test_edited"}: true, {".", "test_reader"}: false}
	dirty := map[lang.UnitID]bool{{".", "test_edited"}: true}
	if problem != "" || s.Result != lang.Red || !maps.Equal(s.Units, units) || !maps.Equal(s.Dirty, dirty) {
		t.Errorf("got %v %v, dirty %v, %q; want red %v, dirty %v", s.Result, s.Units, s.Dirty, problem, units, dirty)
	}
}
