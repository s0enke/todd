package golang

import (
	"maps"
	"testing"
)

// ParseFlips keeps only the types the analysis proved do not flip (gain no
// interface). A type it marks flip or unknown, and broken output, are not
// kept: unknown counts as a flip, the fail-safe (#1054).
func TestParseFlips(t *testing.T) {
	got, err := Go{}.ParseFlips([]byte(`{"box":"noflip","pair":"flip","gen":"unknown"}`))
	if err != nil || !maps.Equal(got, map[string]bool{"box": true}) {
		t.Errorf("ParseFlips = %v, %v; want {box:true} (only the proven no-flip)", got, err)
	}
	if _, err := (Go{}).ParseFlips([]byte("{")); err == nil {
		t.Error("broken output: want an error, so the caller treats every type as a flip")
	}
}
