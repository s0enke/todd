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

// A test gone since the map was made is asked for no more, also when a data
// file it read changed (#1528): a run of its name alone would run no test.
func TestStateRunsNoReaderGoneSinceTheMap(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	files := map[string]string{
		"edited_test.toy": "test_edited() {\n\t[ 1 = 1 ]\n}\n",
		"reader_test.toy": "test_reader() {\n\tcat data/in.txt\n}\ntest_stays() {\n\t[ 1 = 1 ]\n}\n",
		"data/in.txt":     "4\n",
	}
	tree := t.TempDir() // the map's files, as a shadow copy has them: no .git
	for f, content := range files {
		fixture.WriteFile(t, filepath.Join(tree, f), content)
	}
	files["reader_test.toy"] = "test_stays() {\n\t[ 1 = 1 ]\n}\n"
	root := fixture.Committed(t, files)
	head, err := staleness.Scan(git.Adapter{}, tree, toy.Toy{})
	if err == nil {
		err = runwire.Kept.SaveHead(root, covermap.Taken{Tree: head, Map: lang.CoverageMap{
			Units: []lang.Unit{
				{Package: ".", Test: "test_edited", Read: &lang.Reads{}},
				{Package: ".", Test: "test_reader", Read: &lang.Reads{Files: []string{"data/in.txt"}}},
				{Package: ".", Test: "test_stays", Read: &lang.Reads{}},
			},
			Packages: map[string]string{".": "."},
		}})
	}
	if err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "data/in.txt"), "5\n")

	s, problem := State(runwire.Kept, git.Adapter{}, toy.Toy{}, config(), root, map[string]string{"edited_test.toy": "test_edited() {\n\t[ 2 = 2 ]\n}\n"}, false)

	units := map[lang.UnitID]bool{{".", "test_edited"}: true, {".", "test_stays"}: true} // no test read the file: its package runs whole
	if problem != "" || s.Result != lang.Green || !maps.Equal(s.Units, units) {
		t.Errorf("got %v %v, %q; want green %v", s.Result, s.Units, problem, units)
	}
}
