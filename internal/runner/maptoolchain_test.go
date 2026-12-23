package runner

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
)

// mapPrinted is toy with a toolchain fingerprint.
type mapPrinted struct{ toy.Toy }

func (mapPrinted) Fingerprint() []string { return []string{"echo", "toolchain"} }

// A coverage map's environment has the check's toolchain, and without a
// check's outcome cache (a checkpoint) its own fingerprint's: both build
// maps into one cache dir, so they agree (#967).
func TestMapEnvironment(t *testing.T) {
	root := t.TempDir()
	c := LoadConfig()
	check := c
	check.Outcomes = &OutcomeCache{Lang: mapPrinted{}, Root: root}

	inCheck, checkpoint := MapEnvironment(mapPrinted{}, check, root), MapEnvironment(mapPrinted{}, c, root)

	if inCheck == "" || inCheck != checkpoint {
		t.Errorf("in a check %q, in a checkpoint %q; want the same, not empty", inCheck, checkpoint)
	}
}
