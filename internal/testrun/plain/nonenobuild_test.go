package plain

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
)

// A coverage run of no unit that ends by itself tells whether the tree
// builds: its cause stays (#2065, Q152).
func TestPlainMapsOfNoUnitThatDoesNotBuild(t *testing.T) {
	t.Parallel()

	a := runner.PlainMaps{toytest.UnitsBy{Script: "echo build-failed a.toy"}, runner.ConfigFrom(nil), t.TempDir()}.Units("", nil, []lang.Unit{})

	if a.TimedOut || a.Problem == "" || a.Cause != "compile-error" {
		t.Errorf("got %+v, want a problem with the cause compile-error", a)
	}
}
