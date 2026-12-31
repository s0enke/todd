package result

import (
	"maps"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
)

// The helpers project: other_test.toy's test uses helpers_test.toy's two.
const (
	helpersFile = "two() {\n\techo 2\n}\ntest_two() {\n\t[ \"$(two)\" = 2 ]\n}\n"
	otherFile   = ". ./helpers_test.toy\ntest_four() {\n\t[ $(($(two) * 2)) = 4 ]\n}\n"
	// helpersThree changes the helper two, and its test with it.
	helpersThree = "two() {\n\techo 3\n}\ntest_two() {\n\t[ \"$(two)\" = 3 ]\n}\n"
)

// A test edit that changes a helper (code of a test file other than its
// tests) runs the package whole, as the map of HEAD would (staleness.StaleThrough,
// #755): a test in another file that uses the helper is seen to break, even
// next to a red step. One that changes only tests runs only the dirty ones.
// Without a map, the package runs whole when the file's code other than its
// tests differs from the base (Q59). The dirty run's units are marked.
func TestStateRunsTheHelpersPackage(t *testing.T) {
	redStep := "two() {\n\techo 3\n}\ntest_two() {\n\t[ \"$(two)\" = 5 ]\n}\n"
	testOnly := "two() {\n\techo 2\n}\ntest_two() {\n\t[ \"$(two)\" != 0 ]\n}\n"
	for _, tc := range []struct {
		name   string
		edit   string
		mapped bool
		result lang.Result
		units  map[lang.UnitID]bool
	}{
		{"a helper changed", helpersThree, true, lang.Red, map[lang.UnitID]bool{{".", "test_two"}: true, {".", "test_four"}: false}},
		{"a helper changed next to a red step", redStep, true, lang.Red, map[lang.UnitID]bool{{".", "test_two"}: false, {".", "test_four"}: false}},
		{"only a test changed", testOnly, true, lang.Green, map[lang.UnitID]bool{{".", "test_two"}: true}},
		{"a helper changed, no map", helpersThree, false, lang.Red, map[lang.UnitID]bool{{".", "test_two"}: true, {".", "test_four"}: false}},
		{"only a test changed, no map", testOnly, false, lang.Green, map[lang.UnitID]bool{{".", "test_two"}: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{"helpers_test.toy": helpersFile, "other_test.toy": otherFile}
			root := fixture.Committed(t, files)
			if tc.mapped {
				tree := t.TempDir() // HEAD's files, as a shadow copy has them: no .git
				for f, content := range files {
					fixture.WriteFile(t, filepath.Join(tree, f), content)
				}
				head, err := staleness.Scan(git.Adapter{}, tree, toy.Toy{})
				if err == nil {
					err = runwire.Kept.SaveHead(root, covermap.Taken{Tree: head, Map: lang.CoverageMap{
						Units:    []lang.Unit{{Package: ".", Test: "test_two"}, {Package: ".", Test: "test_four"}},
						Packages: map[string]string{".": "."},
					}})
				}
				if err != nil {
					t.Fatal(err)
				}
			}

			s, problem := State(runwire.Kept, git.Adapter{}, toy.Toy{}, config(), root, map[string]string{"helpers_test.toy": tc.edit}, false)

			dirty := map[lang.UnitID]bool{{".", "test_two"}: true}
			if problem != "" || s.Result != tc.result || !maps.Equal(s.Units, tc.units) || !maps.Equal(s.Dirty, dirty) {
				t.Errorf("got %v %v, dirty %v, %q; want %v %v, dirty %v", s.Result, s.Units, s.Dirty, problem, tc.result, tc.units, dirty)
			}
		})
	}
}

// unitsSeen is toy that keeps the units of each units run it is asked for.
type unitsSeen struct {
	toy.Toy
	runs *[][]lang.Unit
}

func (k unitsSeen) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	*k.runs = append(*k.runs, units)
	return k.Toy.UnitsCommand(limit, units)
}

// Without a map, a changed helper runs the dirty tests' package whole, not
// every test: one unit of that package, with no test named (#755).
func TestStateRunsOnlyTheHelpersPackage(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"helpers_test.toy": helpersFile, "other_test.toy": otherFile})
	var runs [][]lang.Unit

	_, problem := State(runwire.Kept, git.Adapter{}, unitsSeen{runs: &runs}, config(), root, map[string]string{"helpers_test.toy": helpersThree}, false)

	ok := len(runs) > 0
	for _, units := range runs {
		ok = ok && len(units) == 1 && units[0].Package == "." && units[0].Test == ""
	}
	if problem != "" || !ok {
		t.Errorf("units runs %v, %q; want each the package . whole", runs, problem)
	}
}
