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
		if kill, pipe := (Exec{KillGrace: tc.set}).Graces(); kill != tc.kill || pipe != tc.pipe {
			t.Errorf("KillGrace %v: graces %v, %v; want %v, %v", tc.set, kill, pipe, tc.kill, tc.pipe)
		}
	}
}

// A set PipeGrace is the pipe grace as it is, whatever the kill grace, and
// leaves the kill grace alone (#1714).
func TestGracesPipeGraceSet(t *testing.T) {
	for _, tc := range []struct{ set, kill time.Duration }{
		{0, 3 * time.Second},
		{100 * time.Millisecond, 100 * time.Millisecond},
	} {
		if kill, pipe := (Exec{KillGrace: tc.set, PipeGrace: 500 * time.Millisecond}).Graces(); kill != tc.kill || pipe != 500*time.Millisecond {
			t.Errorf("KillGrace %v, PipeGrace 500ms: graces %v, %v; want %v, 500ms", tc.set, kill, pipe, tc.kill)
		}
	}
}
