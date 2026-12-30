package golang

import "testing"

// The answer null names no file: it is an error, never an empty answer
// (#2228).
func TestParseBindingsOfNull(t *testing.T) {
	if got, err := (Go{}).ParseBindings([]byte("null\n")); err == nil {
		t.Errorf("got %v, want an error", got)
	}
}
