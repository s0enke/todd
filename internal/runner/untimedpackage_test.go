package runner

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
)

// extraPackageToy is timedToy whose run also reports a package none of its
// units is in, as a FirstPass package (#418).
type extraPackageToy struct{ timedToy }

func (extraPackageToy) UnitsCommand(_ func([]lang.Unit) time.Duration, _ []lang.Unit) []string {
	return []string{"printf", "%s", "package calc pass 5\npackage extra pass 5\n"}
}

// A package the run reports with no unit in units has no expected time
// (roborev 545): the map timed none of its tests.
func TestUnitsRunLogsNoExpectedTimeForAPackageWithoutUnits(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})

	got := timesByPackage(t, extraPackageToy{}, root, []lang.Unit{{Package: "calc", Test: "test_add", Elapsed: time.Second}})

	if extra := got["extra"]; extra.ExpectedMs != nil || extra.Actual == 0 {
		t.Errorf("extra: got %+v, want no expected time, an actual time", extra)
	}
}

// timesByPackage runs units of root in l, a timedToy, with a 1m limit and
// returns its PackageTimed events by package. The run must emit the ToolRan of
// its command (printf): without it, no package time would say nothing.
func timesByPackage(t *testing.T, l lang.Language, root string, units []lang.Unit) map[string]domainevent.PackageTimed {
	t.Helper()
	var heard domaineventtest.Memory
	c := LoadConfig()
	c.Events, c.Metrics = &heard, "" // no file that TODD_METRICS names
	c.UnitTimeout = time.Minute
	if _, _, _, problem := UnitsRunBy(git.Adapter{}, l, c, root, nil, units); problem != "" {
		t.Fatal(problem)
	}
	if !slices.ContainsFunc(eventsOf[domainevent.ToolRan](&heard), func(e domainevent.ToolRan) bool { return slices.Contains(e.Argv, "printf") }) {
		t.Fatalf("events %+v, want the ToolRan of the units run", heard.Events())
	}
	got := map[string]domainevent.PackageTimed{}
	for _, e := range eventsOf[domainevent.PackageTimed](&heard) {
		got[e.Package] = e
	}
	return got
}
