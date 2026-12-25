package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// unitsUnderLink is toy with the units command underLink.
type unitsUnderLink struct {
	toy.Toy
	ran string
}

func (u unitsUnderLink) Units(time.Duration, []lang.Unit) *lang.Analysis { return underLink(u.ran) }

// A helper that can't be written stops the coverage run before its command
// starts (#1480).
func TestCoverageUnitsRunsNothingOnAWriteError(t *testing.T) {
	t.Parallel()
	runsNothing(t, func(shadow, ran string) error {
		werr, timedOut, err, cov, perr := CoverageUnits(unitsUnderLink{ran: ran}, ConfigFrom(nil), nil, shadow)
		if timedOut || err != nil || perr != nil || cov.Units != nil {
			t.Errorf("timed out %v, run error %v, parse error %v, units %v; want none", timedOut, err, perr, cov.Units)
		}
		return werr
	})
}
