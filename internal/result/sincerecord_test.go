package result

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// namesSeen is toy that keeps the names of each dirty run it is asked for.
type namesSeen struct {
	toy.Toy
	names *[][]string
}

func (k namesSeen) NamedTestsCommand(timeout time.Duration, names []string) []string {
	*k.names = append(*k.names, names)
	return k.Toy.NamedTestsCommand(timeout, names)
}

// recordTree makes files, the tree as it is on disk, the last green.
func recordTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
}

// Dirty tests, and whether only tests changed, count since the last green,
// not since HEAD (#559): a file an earlier cycle changed is as at the
// record. A test edit's helpers compare with the record too: a helper put
// back as at HEAD changed since the last green, so its package runs whole.
func TestStateSinceTheRecord(t *testing.T) {
	t.Run("a test file of an earlier cycle is not dirty", func(t *testing.T) {
		root, _ := toyProject(t)
		fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), toyMore)
		recordTree(t, root, map[string]string{"calc.toy": toyCalc, "zero.toy": toyZero, "calc_test.toy": toyMore})
		var names [][]string

		_, problem := State(runwire.Kept, git.Adapter{}, namesSeen{names: &names}, config(), root, map[string]string{"zero.toy": "zero() {\n\techo 1\n}\n"}, false)

		if problem != "" || len(names) == 0 || len(names[0]) != 0 {
			t.Errorf("dirty runs %v, %q; want the first to name no test", names, problem)
		}
	})
	t.Run("AfterGreen: a test file of an earlier cycle is not dirty", func(t *testing.T) {
		root, _ := toyProject(t)
		fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), toyMore)
		recordTree(t, root, map[string]string{"calc.toy": toyCalc, "zero.toy": toyZero, "calc_test.toy": toyMore})
		var names [][]string

		_, problem := AfterGreen(runwire.Kept, git.Adapter{}, namesSeen{names: &names}, config(), root, map[string]string{"zero.toy": "zero() {\n\techo 1\n}\n"})

		if problem != "" || len(names) == 0 || len(names[0]) != 0 {
			t.Errorf("dirty runs %v, %q; want the first to name no test", names, problem)
		}
	})
	t.Run("a production file of an earlier cycle leaves a test edit test-only", func(t *testing.T) {
		root, log := toyProject(t)
		fixture.WriteFile(t, filepath.Join(root, "calc.toy"), toySwap)
		recordTree(t, root, map[string]string{"calc.toy": toySwap, "zero.toy": toyZero, "calc_test.toy": toyTest})
		l := toyCanned{dirty: toyGreen, all: toyGreen, log: log}

		s, problem := State(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"calc_test.toy": toyMore}, false)

		if got := runs(t, log); problem != "" || s.Result != lang.Green || !slices.Equal(got, []string{"dirty"}) {
			t.Errorf("got %v %q, runs %v; want green, runs [dirty]", s.Result, problem, got)
		}
	})
	t.Run("a helper put back as at HEAD", func(t *testing.T) {
		t.Setenv("XDG_CACHE_HOME", t.TempDir())
		root := fixture.Committed(t, map[string]string{"helpers_test.toy": helpersFile, "other_test.toy": otherFile})
		six := ". ./helpers_test.toy\ntest_four() {\n\t[ $(($(two) * 2)) = 6 ]\n}\n" // other_test.toy, as the last green has it
		fixture.WriteFile(t, filepath.Join(root, "helpers_test.toy"), helpersThree)
		fixture.WriteFile(t, filepath.Join(root, "other_test.toy"), six)
		recordTree(t, root, map[string]string{"helpers_test.toy": helpersThree, "other_test.toy": six})

		s, problem := State(runwire.Kept, git.Adapter{}, toy.Toy{}, config(), root, map[string]string{"helpers_test.toy": helpersFile}, false)

		units := map[lang.UnitID]bool{{".", "test_two"}: true, {".", "test_four"}: false}
		dirty := map[lang.UnitID]bool{{".", "test_two"}: true}
		if problem != "" || s.Result != lang.Red || !maps.Equal(s.Units, units) || !maps.Equal(s.Dirty, dirty) {
			t.Errorf("got %v %v, dirty %v, %q; want red %v, dirty %v", s.Result, s.Units, s.Dirty, problem, units, dirty)
		}
	})
}
