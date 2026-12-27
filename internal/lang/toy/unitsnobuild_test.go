package toy

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The error of a coverage run that does not build says so by its type, and
// names the file (#2044).
func TestParseUnitsBuildFailedIsNoBuild(t *testing.T) {
	_, err := Toy{}.ParseUnits([]byte("build-failed calc.toy\n"))

	if !errors.Is(err, lang.ErrNoBuild) || err.Error() != "toy file does not build: calc.toy" {
		t.Errorf("got %v, want lang.ErrNoBuild for calc.toy", err)
	}
}
