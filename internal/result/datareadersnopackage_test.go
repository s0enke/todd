package result

import (
	"maps"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
)

// A changed data file with no package above it leaves the map no answer
// (all), but the map still knows its readers: a test edit runs them (#1528).
func TestStateRunsTheReadersOfADataFileInNoPackage(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	files := map[string]string{
		"q/edited_test.toy": "test_edited() {\n\t[ 1 = 1 ]\n}\n",
		"p/reader_test.toy": "test_reader() {\n\t[ \"$(cat data/in.txt)\" = 4 ]\n}\ntest_other() {\n\t[ 3 = 3 ]\n}\n",
		"data/in.txt":       "4\n",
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
				{Package: "q", Test: "test_edited", Read: &lang.Reads{}},
				{Package: "p", Test: "test_reader", Read: &lang.Reads{Files: []string{"data/in.txt"}}},
				{Package: "p", Test: "test_other", Read: &lang.Reads{}},
			},
			Packages: map[string]string{"p": "p", "q": "q"},
		}})
	}
	if err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "data/in.txt"), "5\n")

	var runs [][]lang.Unit

	s, problem := State(runwire.Kept, git.Adapter{}, unitsSeen{runs: &runs}, config(), root, map[string]string{"q/edited_test.toy": "test_edited() {\n\t[ 2 = 2 ]\n}\n"}, false)

	units := map[lang.UnitID]bool{{"q", "test_edited"}: true, {"p", "test_reader"}: false}
	if problem != "" || s.Result != lang.Red || !maps.Equal(s.Units, units) {
		t.Errorf("got %v %v, %q; want red %v", s.Result, s.Units, problem, units)
	}
	if want := [][]lang.Unit{{{Package: "p", Test: "test_reader"}}}; !reflect.DeepEqual(runs, want) {
		t.Errorf("asked for %v, want %v", runs, want)
	}
}
