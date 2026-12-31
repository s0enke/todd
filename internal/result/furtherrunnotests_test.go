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

// A changed data file whose package has no test gives the test edit's further
// run nothing to run (#1528). That is no reason to deny the edit, and a package
// that fails before its tests looks the same: all tests say which it is. A
// further run that breaks in another way counts as it is.
func TestStateRunsAllTestsForAFurtherRunWithoutTests(t *testing.T) {
	for _, c := range []struct {
		name       string
		units, all string
		result     lang.Result
		cause      string
		runs       []string
	}{
		{"all tests pass", toyNone, toyGreen, lang.Green, "", []string{"dirty", "units", "all"}},
		{"a test fails", toyNone, toyRed, lang.Red, "", []string{"dirty", "units", "all"}},
		{"the further run does not build", toyBroken, toyGreen, lang.Amber, "compile-error", []string{"dirty", "units"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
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
			log := filepath.Join(t.TempDir(), "runs")
			l := toyCanned{dirty: toyGreen, units: c.units, all: c.all, log: log}

			s, problem := State(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"q/edited_test.toy": "test_edited() {\n\t[ 2 = 2 ]\n}\n"}, false)

			if got := runs(t, log); problem != "" || s.Result != c.result || s.Cause != c.cause || !slices.Equal(got, c.runs) {
				t.Errorf("got %v %q %q, runs %v; want %v %q, runs %v", s.Result, s.Cause, problem, got, c.result, c.cause, c.runs)
			}
		})
	}
}
