package runner

import (
	"errors"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// unitsBy is toy whose units command is the shell script it holds.
type unitsBy struct {
	toy.Toy
	script string
}

func (u unitsBy) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", u.script}}
}

// A coverage run that fails and says no reason that the adapter knows did not
// take place, also if it printed something: an exec prefix may print its
// error on stdout (#2065). The adapter's own reason stays the only one.
func TestCoverageUnitsOfAFailedCommand(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		script  string
		err     error
		noBuild bool
	}{
		"prints its error": {"echo no container; echo why >&2; exit 3", ErrTestCommand{3, "why"}, false},
		"does not build":   {"echo build-failed a.toy; exit 3", nil, true},
		"succeeds":         {"echo pass test_a", nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err, _, perr := CoverageUnits(unitsBy{script: c.script}, ConfigFrom(nil), []lang.Unit{}, t.TempDir())

			if err != c.err || errors.Is(perr, lang.ErrNoBuild) != c.noBuild {
				t.Errorf("run error %v, parse error %v; want %v, does not build %v", err, perr, c.err, c.noBuild)
			}
		})
	}
}
