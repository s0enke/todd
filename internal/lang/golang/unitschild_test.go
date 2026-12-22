package golang

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The map says of a block whether a child process of the test ran it
// (#1740), as the units helper prints it.
func TestParseUnitsChild(t *testing.T) {
	m, err := (Go{}).ParseUnits([]byte(`{"Units":[{"Package":"p","Test":"TestA","Ran":[{"File":"a.go","From":1,"To":2,"Child":true},{"File":"b.go","From":3,"To":4}]}]}`))
	want := []lang.Block{{File: "a.go", From: 1, To: 2, Child: true}, {File: "b.go", From: 3, To: 4}}
	if err != nil || len(m.Units) != 1 || !slices.Equal(m.Units[0].Ran, want) {
		t.Errorf("got %+v, %v, want the blocks %+v", m.Units, err, want)
	}
}
