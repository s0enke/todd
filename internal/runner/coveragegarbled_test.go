package runner

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// garbled is a language whose adapter cannot parse what its units command
// printed, as Go's cannot parse an error of the exec prefix.
type garbled struct{ toytest.UnitsBy }

func (garbled) ParseUnits([]byte) (lang.CoverageMap, error) {
	return lang.CoverageMap{}, errors.New("no JSON")
}

// A failed coverage command is named also if the adapter cannot parse its
// output: its exit code and stderr tell why (#2065).
func TestCoverageUnitsOfAFailedCommandItCannotParse(t *testing.T) {
	t.Parallel()
	l := garbled{toytest.UnitsBy{Script: "echo no container; echo why >&2; exit 3"}}

	_, _, err, _, _ := CoverageUnits(l, ConfigFrom(nil), nil, t.TempDir())

	if want := (ErrTestCommand{3, "why"}); err != want {
		t.Errorf("run error %v, want %v", err, want)
	}
}
