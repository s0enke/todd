package main

import (
	"testing"
	"time"
)

// A unit was cut if it failed and ran as long as its own limit (#1458).
func TestUnitCut(t *testing.T) {
	for name, tc := range map[string]struct {
		u    unit
		want bool
	}{
		"stopped at its limit":    {unit{Failed: true, Elapsed: 12 * time.Second, limit: "12s"}, true},
		"failed before its limit": {unit{Failed: true, Elapsed: 11 * time.Second, limit: "12s"}, false},
		"failed, no own limit":    {unit{Failed: true, Elapsed: 12 * time.Second}, false},
		"passed as it ran out":    {unit{Elapsed: 12 * time.Second, limit: "12s"}, false},
	} {
		if got := tc.u.cut(); got != tc.want {
			t.Errorf("%s: cut %v, want %v", name, got, tc.want)
		}
	}
}
