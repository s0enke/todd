package refactor

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// A test edit's mutants run on the tree after it, so a test that the edit
// deletes is in no run (#2127), neither of the own-package gate nor of the
// "changed tests since" step.
func TestADeletedTestIsInNoMutationRun(t *testing.T) {
	const again = "test_again() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	t.Run("own package", func(t *testing.T) {
		t.Setenv("XDG_CACHE_HOME", t.TempDir())
		root := fixture.Committed(t, map[string]string{"calc.toy": sinceCalc, "calc_test.toy": sinceTests + again})
		var runs [][]string

		v := TestRefactorCheck(runwire.Broker, git.Adapter{}, selectionRunSeen{runs: &runs}, headConfig(), root, "calc_test.toy", sinceTests)

		if v.Verdict != "allow" || v.Cause != "refactor" {
			t.Errorf("got %+v, want allow refactor", v)
		}
		if len(runs) == 0 || slices.ContainsFunc(runs, func(tests []string) bool { return !slices.Equal(tests, []string{"test_add", "test_sub"}) }) {
			t.Errorf("mutation runs of %q, want each of test_add and test_sub", runs)
		}
	})
	t.Run("changed tests since", func(t *testing.T) {
		t.Setenv("XDG_CACHE_HOME", t.TempDir())
		root := sinceRoot(t)
		fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sinceStrengthened+again)
		var runs [][]string

		v := ChangedTestsSince(runwire.Broker, runwire.Kept, git.Adapter{}, selectionRunSeen{runs: &runs}, headConfig(), root, "calc_test.toy", sinceStrengthened)

		if v.Verdict != "allow" {
			t.Errorf("got %+v, want allow", v)
		}
		if len(runs) == 0 || slices.ContainsFunc(runs, func(tests []string) bool { return slices.Contains(tests, "test_again") }) {
			t.Errorf("mutation runs of %q, want some, none of test_again", runs)
		}
	})
}

// unmappedAfter is toyScripted whose coverage map does not build on the tree
// after the edit.
type unmappedAfter struct{ toyScripted }

func (k unmappedAfter) Units(d time.Duration, units []lang.Unit) *lang.Analysis {
	built := k.toyScripted.Units(d, units).Argv
	return &lang.Analysis{Argv: append([]string{"sh", "-c", `if ` + toyEdited + `; then exit 1; fi; shift 2; exec "$@"`, "sh", "", toyMark}, built...)}
}

// A test-only package's pass one chooses by the map of the tree after the
// edit (#2127): if that one does not build, each package runs whole, and its
// selection line says why.
func TestOfTestOnlyPackageChoosesByTheMapOfTheTreeAfterTheEdit(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "e2e/e2e_test.toy": toyE2E})
	k := unmappedAfter{toyScripted{named: toyGreen, cov: toyCovE2E, after: toyReport("survived"), log: filepath.Join(t.TempDir(), "runs")}}
	c := headConfig()
	heard := hear(&c)

	v := TestRefactorCheck(runwire.Broker, git.Adapter{}, k, c, root, "e2e/e2e_test.toy", toyE2EWorded)

	if v.Verdict != "allow" || v.Cause != "refactor" {
		t.Errorf("got %+v, want allow refactor", v)
	}
	if selected := eventsOf[domainevent.TestsSelected](heard); len(selected) != 1 || !strings.HasPrefix(selected[0].Whole, "no map: ") {
		t.Errorf("selections %+v, want one, whole for the map run's problem", selected)
	}
}
