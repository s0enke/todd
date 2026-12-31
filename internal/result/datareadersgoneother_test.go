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

// If the only reader of a changed data file is gone since the map was made,
// the run asks for the file's package whole, and not for the gone test
// (#1528): a run of its name would find no test.
func TestStateAsksForThePackageOfAReaderGoneSinceTheMap(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	files := map[string]string{
		"p/edited_test.toy": "test_edited() {\n\t[ 1 = 1 ]\n}\n",
		"p/reader_test.toy": "test_reader() {\n\tcat p/data/in.txt\n}\ntest_stays() {\n\t[ 1 = 1 ]\n}\n",
		"p/data/in.txt":     "4\n",
	}
	tree := t.TempDir() // the map's files, as a shadow copy has them: no .git
	for f, content := range files {
		fixture.WriteFile(t, filepath.Join(tree, f), content)
	}
	files["p/reader_test.toy"] = "test_stays() {\n\t[ 1 = 1 ]\n}\n"
	root := fixture.Committed(t, files)
	head, err := staleness.Scan(git.Adapter{}, tree, toy.Toy{})
	if err == nil {
		err = runwire.Kept.SaveHead(root, covermap.Taken{Tree: head, Map: lang.CoverageMap{
			Units: []lang.Unit{
				{Package: "p", Test: "test_edited", Read: &lang.Reads{}},
				{Package: "p", Test: "test_reader", Read: &lang.Reads{Files: []string{"p/data/in.txt"}}},
				{Package: "p", Test: "test_stays", Read: &lang.Reads{}},
			},
			Packages: map[string]string{"p": "p"},
		}})
	}
	if err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "p/data/in.txt"), "5\n")
	var runs [][]lang.Unit

	s, problem := State(runwire.Kept, git.Adapter{}, unitsSeen{runs: &runs}, config(), root, map[string]string{"p/edited_test.toy": "test_edited() {\n\t[ 2 = 2 ]\n}\n"}, false)

	asked := map[lang.UnitID]bool{}
	for _, run := range runs {
		for _, u := range run {
			asked[lang.UnitID{u.Package, u.Test}] = true
		}
	}
	units := map[lang.UnitID]bool{{"p", "test_edited"}: true, {"p", "test_stays"}: true}
	if problem != "" || s.Result != lang.Green || !maps.Equal(s.Units, units) || !asked[lang.UnitID{"p", ""}] || asked[lang.UnitID{"p", "test_reader"}] {
		t.Errorf("got %v %v, %q, asked for %v; want green %v, asked for p whole and not for its test_reader", s.Result, s.Units, problem, asked, units)
	}
}
