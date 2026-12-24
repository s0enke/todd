package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// mapOf is toy whose coverage run answers with units.
type mapOf struct {
	toy.Toy
	units []lang.Unit
}

func (m mapOf) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"true"}}
}

func (m mapOf) ParseUnits([]byte) (lang.CoverageMap, error) {
	return lang.CoverageMap{Units: m.units}, nil
}

// Each unit a coverage run answers with says the limit it ran by (#1458),
// which tells a cut unit from one that failed: a data set that of the test
// asked for. One without a limit of its own, or not asked for, has none.
func TestCoverageUnitsSaysEachUnitsLimit(t *testing.T) {
	t.Parallel()
	l := mapOf{units: []lang.Unit{
		{Package: "p", Test: "test_other"},
		{Package: "p", Test: "test_new"},
		{Package: "p", Test: "test_timed"},
		{Package: "p", Test: "test_table/a"},
	}}
	c := LoadConfig()
	c.TestTimeout = time.Minute

	_, _, _, m, _ := CoverageUnits(l, c, []lang.Unit{
		{Package: "p", Test: "test_new"},
		{Package: "p", Test: "test_timed", Elapsed: time.Second},
		{Package: "p", Test: "test_table", Elapsed: 2 * time.Second},
	}, t.TempDir())

	want := []time.Duration{0, 0, 12 * time.Second, 14 * time.Second}
	if len(m.Units) != len(want) {
		t.Fatalf("%d units, want %d", len(m.Units), len(want))
	}
	for i, u := range m.Units {
		if u.Limit != want[i] {
			t.Errorf("%s: limit %v, want %v", u.Test, u.Limit, want[i])
		}
	}
}
