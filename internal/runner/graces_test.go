package runner

import (
	"testing"
	"time"
)

// A run's kill grace is its KillGrace, killGrace (3 s) if zero, and Wait
// keeps its pipes a second past that (#940, #996): a test sets ms, not s.
func TestGraces(t *testing.T) {
	for _, tc := range []struct{ set, kill, pipe time.Duration }{
		{0, 3 * time.Second, 4 * time.Second},
		{100 * time.Millisecond, 100 * time.Millisecond, 1100 * time.Millisecond},
	} {
		if kill, pipe := (Exec{KillGrace: tc.set}).graces(); kill != tc.kill || pipe != tc.pipe {
			t.Errorf("KillGrace %v: graces %v, %v; want %v, %v", tc.set, kill, pipe, tc.kill, tc.pipe)
		}
	}
}
