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

// A changed data file whose package has no test does not deny a test edit
// (#1528). Toy runs every test for a whole package; for a further run that
// finds no test, see TestStateRunsAllTestsForAFurtherRunWithoutTests.
func TestStateTakesAPackageWithoutTestsForAChangedDataFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	files := map[string]string{
		"q/edited_test.toy": "test_edited() {\n\t[ 1 = 1 ]\n}\n",
		"e/data/in.txt":     "4\n",
	}
	root := fixture.Committed(t, files)
	tree := t.TempDir() // HEAD's files, as a shadow copy has them: no .git
	for f, content := range files {
		fixture.WriteFile(t, filepath.Join(tree, f), content)
	}
	head, err := staleness.Scan(git.Adapter{}, tree, toy.Toy{})
	if err == nil {
		err = runwire.Kept.SaveHead(root, covermap.Taken{Tree: head, Map: lang.CoverageMap{
			Units:    []lang.Unit{{Package: "q", Test: "test_edited", Read: &lang.Reads{}}},
			Packages: map[string]string{"e": "e", "q": "q"},
		}})
	}
	if err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "e/data/in.txt"), "5\n")

	s, problem := State(runwire.Kept, git.Adapter{}, toy.Toy{}, config(), root, map[string]string{"q/edited_test.toy": "test_edited() {\n\t[ 2 = 2 ]\n}\n"}, false)

	units := map[lang.UnitID]bool{{"q", "test_edited"}: true}
	if problem != "" || s.Result != lang.Green || s.Cause != "" || !maps.Equal(s.Units, units) {
		t.Errorf("got %v %q %v, %q; want green %v", s.Result, s.Cause, s.Units, problem, units)
	}
}
