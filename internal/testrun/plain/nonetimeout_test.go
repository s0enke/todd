package plain

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
)

// A coverage run of no unit that is killed at its own limit ran no test, so
// it tells nothing about the tree: a problem without a cause. A run of every
// unit or of some has the cause timeout (#2065, Q152).
func TestPlainMapsOfNoUnitKilledAtItsLimit(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		only  []lang.Unit
		cause string
	}{
		"no unit":    {[]lang.Unit{}, ""},
		"every unit": {nil, "timeout"},
		"one unit":   {[]lang.Unit{{Package: ".", Test: "test_a"}}, "timeout"},
	} {
		t.Run(name, func(t *testing.T) {
			conf := runner.ConfigFrom(nil)
			conf.After = func(time.Duration) <-chan time.Time {
				at := make(chan time.Time, 1)
				at <- time.Now()
				return at
			}

			a := runner.PlainMaps{toytest.UnitsBy{Script: "sleep 60"}, conf, t.TempDir()}.Units("", nil, c.only)

			if !a.TimedOut || a.Problem == "" || a.Cause != c.cause {
				t.Errorf("got %+v, want a problem of a run that timed out, cause %q", a, c.cause)
			}
		})
	}
}
