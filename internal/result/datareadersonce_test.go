package result

import (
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

// A dirty test that read a changed data file is not run a second time as its
// reader (#1528): the dirty run has its result.
func TestStateRunsADirtyReaderOnce(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	files := map[string]string{
		"reader_test.toy": "test_reader() {\n\t[ \"$(cat data/in.txt)\" = 4 ]\n}\n",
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
			Units:    []lang.Unit{{Package: ".", Test: "test_reader", Read: &lang.Reads{Files: []string{"data/in.txt"}}}},
			Packages: map[string]string{".": "."},
		}})
	}
	if err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "data/in.txt"), "5\n")
	var runs [][]lang.Unit

	s, problem := State(runwire.Kept, git.Adapter{}, unitsSeen{runs: &runs}, config(), root, map[string]string{"reader_test.toy": "test_reader() {\n\t[ \"$(cat data/in.txt)\" = 5 ]\n}\n"}, false)

	if problem != "" || s.Result != lang.Green || len(runs) != 0 {
		t.Errorf("got %v, units runs %v, %q; want green from the dirty run alone", s.Result, runs, problem)
	}
}
