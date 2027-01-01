package logfile

import (
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
)

// The line of a check that stopped at a settled red has a name and no fields
// of its own (#2362): the log adds the id of the check, which joins it to the
// verdict.
func TestEventLineOfACheckStoppedAtRed(t *testing.T) {
	msg, args := EventLine(domainevent.CheckStoppedAtRed{})

	if msg != "stopped at red" || len(args) != 0 {
		t.Errorf("line %q %v, want \"stopped at red\" without fields", msg, args)
	}
}
