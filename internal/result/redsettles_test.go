package result

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
)

// runKinds is toy that keeps the kind of each test run, in order: named for
// one of tests by name, units for one of the units of a map.
type runKinds struct {
	toy.Toy
	runs *[]string
}

func (k runKinds) NamedTestsCommand(limit time.Duration, names []string) []string {
	*k.runs = append(*k.runs, "named")
	return k.Toy.NamedTestsCommand(limit, names)
}

func (k runKinds) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	*k.runs = append(*k.runs, "units")
	return k.Toy.UnitsCommand(limit, units)
}

// helpersGreen is the helpers project with the map of its last green, whose
// tree has the bindings b.
func helpersGreen(t *testing.T, b lang.Bindings) (root string, c runner.Config) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", home)
	t.Setenv("HOME", home) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	files := map[string]string{"helpers_test.toy": helpersFile, "other_test.toy": otherFile}
	root = fixture.Committed(t, files)
	tree := t.TempDir() // the files as a shadow copy has them: no .git
	for f, content := range files {
		fixture.WriteFile(t, filepath.Join(tree, f), content)
	}
	green, err := staleness.Scan(git.Adapter{}, tree, toy.Toy{})
	if err != nil {
		t.Fatal(err)
	}
	c = config()
	c.T0 = true
	green.Bindings, green.Environment = b, runner.MapEnvironment(toy.Toy{}, c, root)
	if err := runwire.Kept.SaveLastGreen(root, covermap.Taken{Tree: green, Map: lang.CoverageMap{
		Units:    []lang.Unit{{Package: ".", Test: "test_two"}, {Package: ".", Test: "test_four"}},
		Packages: map[string]string{".": "."},
	}}); err != nil {
		t.Fatal(err)
	}
	return root, c
}

// failingStep is a new test that fails, at the end of a test file.
const failingStep = "test_three() {\n\t[ \"$(two)\" = 3 ]\n}\n"

// A red run of the dirty tests is the state after a test edit if no package
// has to run as a whole (#2361): no refresh of the map and no further run.
// The path with both stays for a package to run whole, without a map, for a
// run that is not red, and for a checkpoint, which has no T0.
func TestStateThenEndsAtARedRun(t *testing.T) {
	for _, tc := range []struct {
		name, edit        string
		noMap, checkpoint bool
		result            lang.Result
		refreshes         int
		runs              []string
	}{
		{"a new failing test", helpersFile + failingStep, false, false, lang.Red, 0, []string{"named"}},
		{"a changed helper too", "two() {\n\techo 4\n}\ntest_two() {\n\t[ \"$(two)\" = 2 ]\n}\n" + failingStep, false, false, lang.Red, 1, []string{"named", "units"}},
		{"no map", helpersFile + failingStep, true, false, lang.Red, 1, []string{"named"}},
		{"a new test that passes", helpersFile + "test_three() {\n\t:\n}\n", false, false, lang.Green, 1, []string{"named"}},
		{"a checkpoint", helpersFile + failingStep, false, true, lang.Red, 1, []string{"named"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, c := helpersGreen(t, nil)
			if tc.noMap {
				if err := runwire.Kept.SaveLastGreen(root, covermap.Taken{Tree: covermap.Tree{Environment: "another"}}); err != nil {
					t.Fatal(err)
				}
			}
			c.T0 = !tc.checkpoint
			var kinds []string
			refreshes := 0

			s, problem := StateThen(runwire.Kept, git.Adapter{}, runKinds{runs: &kinds}, c, root, map[string]string{"helpers_test.toy": tc.edit}, false, func() { refreshes++ })

			if problem != "" || s.Result != tc.result || refreshes != tc.refreshes || !slices.Equal(kinds, tc.runs) {
				t.Errorf("got %v %q, %d refreshes, runs %v; want %v, %d refreshes, runs %v", s.Result, problem, refreshes, kinds, tc.result, tc.refreshes, tc.runs)
			}
		})
	}
}

// noBindings is toy whose helper for the bindings fails on each tree.
type noBindings struct{ toy.Toy }

func (noBindings) BindingsCommand() *lang.Analysis {
	return &lang.Analysis{Argv: []string{"false"}}
}

func (noBindings) ParseBindings([]byte) (lang.Bindings, error) { return lang.Bindings{}, nil }

// A tool that fails in the work that a red run makes needless is no problem
// of the check (#2361): the verdict does not need it (Q22).
func TestStateThenEndsAtARedRunWithoutTheBindings(t *testing.T) {
	root, c := helpersGreen(t, lang.Bindings{})

	s, problem := StateThen(runwire.Kept, git.Adapter{}, noBindings{}, c, root, map[string]string{"helpers_test.toy": helpersFile + failingStep}, false, func() {})

	if problem != "" || s.Result != lang.Red {
		t.Errorf("got %v, problem %q; want red and no problem", s.Result, problem)
	}
}
