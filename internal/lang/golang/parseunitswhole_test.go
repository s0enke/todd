package golang

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The map says which tests its run ran whole to their end, as the units
// helper wrote it (#2060). That is the run's: a map kept on disk has none.
func TestParseUnitsReadsTheWholeTests(t *testing.T) {
	m, err := Go{}.ParseUnits([]byte(`{"Units":[{"Package":"example.com/calc","Test":"TestTab/a"}],"Packages":{"example.com/calc":"calc"},` +
		`"Whole":[["example.com/calc","TestTab"]]}`))
	if err != nil {
		t.Fatal(err)
	}
	if want := []lang.UnitID{{"example.com/calc", "TestTab"}}; !slices.Equal(m.Whole, want) {
		t.Errorf("whole tests %v, want %v", m.Whole, want)
	}
	if b, err := json.Marshal(m); err != nil || strings.Contains(string(b), "Whole") {
		t.Errorf("kept as %s, %v; want no whole tests", b, err)
	}
}
