package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// sleepsUnparsed is toy whose units command sleeps past any limit, and whose
// parse of its output says that the tree does not build.
type sleepsUnparsed struct{ toy.Toy }

func (sleepsUnparsed) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sleep", "60"}}
}

func (sleepsUnparsed) ParseUnits([]byte) (lang.CoverageMap, error) {
	return lang.CoverageMap{}, lang.ErrNoBuild
}

// A coverage run that was killed names the limit that stopped it, and its
// output is not parsed: it is no fact about the build (#2097).
func TestCoverageUnitsOfAKilledRunNamesTheLimit(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		until time.Time
		want  string
	}{
		{"its own limit", time.Time{}, "the run took longer than TODD_TEST_TIMEOUT (10m0s)"},
		{"the deadline of the check", time.Now().Add(time.Minute), "the check's deadline stopped the run"},
	} {
		c := ConfigFrom(nil)
		c.TestTimeout, c.Until, c.After = 10*time.Minute, tc.until, toytest.FireNow

		werr, timedOut, err, _, perr := CoverageUnits(sleepsUnparsed{}, c, nil, t.TempDir())

		if werr != nil || !timedOut || err == nil || err.Error() != tc.want || perr != nil {
			t.Errorf("%s: got %v, timed out %v, %v, %v; want timed out with only %q", tc.name, werr, timedOut, err, perr, tc.want)
		}
	}
}
