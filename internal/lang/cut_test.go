package lang

import (
	"testing"
	"time"
)

// A unit was cut if it failed and ran as long as its own limit (#1458).
func TestUnitCut(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		u    Unit
		want bool
	}{
		"stopped at its limit":    {Unit{Failed: true, Elapsed: 12 * time.Second, Limit: 12 * time.Second}, true},
		"failed before its limit": {Unit{Failed: true, Elapsed: 11 * time.Second, Limit: 12 * time.Second}, false},
		"failed, no own limit":    {Unit{Failed: true, Elapsed: 12 * time.Second}, false},
		"passed as it ran out":    {Unit{Elapsed: 12 * time.Second, Limit: 12 * time.Second}, false},
	} {
		if got := c.u.Cut(); got != c.want {
			t.Errorf("%s: cut %v, want %v", name, got, c.want)
		}
	}
}
