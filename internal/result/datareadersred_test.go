package result

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
)

// A test edit whose own tests are red stays red whatever the readers of a
// changed data file say (#1528): they do not run.
func TestStateRunsNoReaderBesideARedTestEdit(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	files := map[string]string{
		"q/edited_test.toy": "test_edited() {\n\t[ 1 = 1 ]\n}\n",
		"p/reader_test.toy": "test_reader() {\n\tcat p/data/in.txt\n}\n",
		"p/data/in.txt":     "4\n",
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
				{Package: "p", Test: "test_reader", Read: &lang.Reads{Files: []string{"p/data/in.txt"}}},
				{Package: "q", Test: "test_edited", Read: &lang.Reads{}},
			},
			Packages: map[string]string{"p": "p", "q": "q"},
		}})
	}
	if err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "p/data/in.txt"), "5\n")
	log := filepath.Join(t.TempDir(), "runs")
	l := toyCanned{dirty: toyRed, units: toyBroken, all: toyGreen, log: log}

	s, problem := State(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"q/edited_test.toy": "test_edited() {\n\t[ 2 = 3 ]\n}\n"}, false)

	if got := runs(t, log); problem != "" || s.Result != lang.Red || !slices.Equal(got, []string{"dirty"}) {
		t.Errorf("got %v %q, runs %v; want red from the dirty run alone", s.Result, problem, got)
	}
}
