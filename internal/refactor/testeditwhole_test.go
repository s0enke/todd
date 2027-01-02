package refactor

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runwire"
)

// A test edit to more than its tests mutates the whole package, through
// the selection, which logs why (#1330): no plain run without a reason.
func TestOfTestEditOfMoreThanTestsLogsTheWholePackage(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	k := toyScripted{named: toyGreen, after: toyReport("survived"), log: filepath.Join(t.TempDir(), "runs")}
	base.Of(git.Adapter{}, k, root) // todd's first check saw the commit: T0 (#560)
	conf := headConfig()
	heard := hear(&conf)

	v := TestRefactorCheck(runwire.Broker, git.Adapter{}, k, conf, root, "calc_test.toy", toySeeded)

	selected := eventsOf[domainevent.TestsSelected](heard)
	if !slices.ContainsFunc(selected, func(s domainevent.TestsSelected) bool { return s.Whole == "every function" }) {
		t.Errorf("verdict %v, selections %+v; want one whole for every function", v, selected)
	}
}
