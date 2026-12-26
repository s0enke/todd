package golang

import (
	"testing"
	"time"
)

// Times reads the preamble's stdout (#1136, #1809): timed is the unmutated tests'
// timed run, which core turns into the limit by Q84's rule, and own is the
// preamble's own time.
func TestPreambleTimes(t *testing.T) {
	timed, own, err := Go{}.Times([]byte(`{"test_ns": 7300000000, "ns": 2500000000}`))

	if err != nil || timed != 7300*time.Millisecond || own != 2500*time.Millisecond {
		t.Errorf("Times = %v, %v, %v; want 7.3s, 2.5s, no error", timed, own, err)
	}
	if _, _, err := (Go{}).Times([]byte("not json")); err == nil {
		t.Error("Times of a broken preamble: no error")
	}
}
