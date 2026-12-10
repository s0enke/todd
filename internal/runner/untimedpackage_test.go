package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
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

	got := packageTimeLines(t, extraPackageToy{}, root, []lang.Unit{{Package: "calc", Test: "test_add", Elapsed: time.Second}})

	if extra := got["extra"]; extra.Expected != nil || extra.Actual == nil {
		t.Errorf("extra: got %+v, want no expected time, an actual time", extra)
	}
}
