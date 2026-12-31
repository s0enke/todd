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

// A red test edit stays red whatever all tests say (#1528): a further run
// without tests beside it does not start them.
func TestStateRunsNotAllTestsBesideARedTestEdit(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	files := map[string]string{
		"q/edited_test.toy": "test_edited() {\n\t[ 1 = 1 ]\n}\n",
		"e/e.toy":           "e() {\n\techo 1\n}\n", // without a file in its dir, e counts as gone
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
	log := filepath.Join(t.TempDir(), "runs")
	l := toyCanned{dirty: toyRed, units: toyNone, all: toyGreen, log: log}

	s, problem := State(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"q/edited_test.toy": "test_edited() {\n\t[ 2 = 3 ]\n}\n"}, false)

	// deps: whether a file names the package e, which runs whole (#2201)
	if got := runs(t, log); problem != "" || s.Result != lang.Red || !slices.Equal(got, []string{"dirty", "deps", "units"}) {
		t.Errorf("got %v %q, runs %v; want red, runs [dirty deps units]", s.Result, problem, got)
	}
}
