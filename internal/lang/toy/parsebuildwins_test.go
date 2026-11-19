package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A package that does not build makes the run amber compile-error, even
// after another package's failing test (#832), as Go's Parse reads it.
func TestParseBuildFailureWins(t *testing.T) {
	r, cause := Toy{}.Parse([]byte("fail test_add\npackage geo\nbuild-failed geo/geo.toy\n"))

	if r != lang.Amber || cause != "compile-error" {
		t.Errorf("got %v, %q; want amber, compile-error", r, cause)
	}
}
