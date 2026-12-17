package golang

import (
	"testing"
	"time"
)

// The map keeps each unit's CPU time as the units helper wrote it (#1439),
// beside its wall time: a selection's CPU limit derives from it.
func TestParseUnitsKeepsEachUnitsCPUTime(t *testing.T) {
	m, err := Go{}.ParseUnits([]byte(`{"Units":[{"Package":"example.com/calc","Test":"TestAdd","Elapsed":3000000000,"CPU":1500000000}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := m.Units[0].CPU; got != 1500*time.Millisecond {
		t.Errorf("cpu %v, want 1.5s", got)
	}
}
