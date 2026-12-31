package result

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// A run can bring more than it was asked for: with no kept map it is of
// every test. If a table then reports itself alone, its result replaces all
// its data sets in the proven map, so each of them is noted as missing, also
// one the run was not asked for (#2060).
func TestProvenMapNotesTheDataSetsItsTableReplaces(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
	root, log := toyProject(t)
	l := wideRun{cov: "pass test_add\npass test_tab\n", log: log}
	lastGreenOf(t, l, root, []lang.Unit{{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_tab/a"}, {Package: ".", Test: "test_tab/b"}})

	_, _, _ = coverageRun(git.Adapter{}, l, config(), root, map[string]string{"calc.toy": toySwap}, []lang.Unit{{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_tab/a"}})

	proven := runwire.Kept.Proven(root)
	if len(proven) != 1 {
		t.Fatalf("%d proven maps, want one", len(proven))
	}
	if want := []lang.UnitID{{".", "test_tab/a"}, {".", "test_tab/b"}}; !slices.Equal(proven[0].Missing, want) {
		t.Errorf("missing %v, want %v", proven[0].Missing, want)
	}
}
