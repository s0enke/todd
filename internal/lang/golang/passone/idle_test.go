package main

import (
	"testing"
	"time"
)

// idle is the rule of the idle cut (#1918): a run that has used under 1 s of
// CPU time is cut, one that has used 1 s or more is kept, and so is one with
// no reading, whatever time comes with it.
func TestIdle(t *testing.T) {
	for _, c := range []struct {
		name    string
		reading func() (time.Duration, bool)
		want    bool
	}{
		{"no CPU time", func() (time.Duration, bool) { return 0, true }, true},
		{"just under 1 s", func() (time.Duration, bool) { return time.Second - time.Nanosecond, true }, true},
		{"1 s", func() (time.Duration, bool) { return time.Second, true }, false},
		{"no reading", func() (time.Duration, bool) { return 0, false }, false},
	} {
		if got := idle(c.reading()); got != c.want {
			t.Errorf("%s: idle = %v, want %v", c.name, got, c.want)
		}
	}
}
