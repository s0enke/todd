package runner

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// No unit asked for stays no unit: nil asks the adapter for every unit
// (#2065).
func TestOnceKeepsNoneApartFromEvery(t *testing.T) {
	if got := once([]lang.Unit{}); got == nil || len(got) != 0 {
		t.Errorf("once of no unit = %#v, want an empty list that is not nil", got)
	}
	if got := once(nil); got != nil {
		t.Errorf("once of every unit = %#v, want nil", got)
	}
}
