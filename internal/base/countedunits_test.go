package base

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A dirty test keeps counting only its own unit's failure (#1207): the
// pre-existing failure of a test named alike in another package stays out.
// A dirty test whose package is unknown keeps the units of its name. A
// touched file a unit ran keeps it counting, and one that ran no code ran
// everything.
func TestCountedUnits(t *testing.T) {
	m := lang.CoverageMap{Units: []lang.Unit{
		{Package: "sub", Test: "test_old", Failed: true, Ran: []lang.Block{{File: "sub/calc.toy", From: 1, To: 2}}},
		{Package: "sub", Test: "test_panics", Failed: true},
		{Package: "sub", Test: "test_broken", Ran: []lang.Block{{File: "sub/calc.toy", From: 1, To: 2}}},
	}}
	now := map[lang.UnitID]bool{{"sub", "test_old"}: false, {"sub", "test_panics"}: false, {"sub", "test_broken"}: false, {".", "test_new"}: true}
	old := map[lang.UnitID]bool{{"sub", "test_old"}: false, {"sub", "test_broken"}: false, {".", "test_new"}: true}
	panics := map[lang.UnitID]bool{{"sub", "test_panics"}: false, {"sub", "test_broken"}: false, {".", "test_new"}: true}
	without := map[lang.UnitID]bool{{"sub", "test_broken"}: false, {".", "test_new"}: true}
	for _, tc := range []struct {
		name    string
		dirty   []lang.UnitID
		touched map[string]bool
		want    map[lang.UnitID]bool
	}{
		{"its own test changed", []lang.UnitID{{"sub", "test_old"}}, nil, old},
		{"a test named alike elsewhere changed", []lang.UnitID{{".", "test_old"}}, nil, without},
		{"its name changed, package unknown", []lang.UnitID{{"", "test_old"}}, nil, old},
		{"another test changed", []lang.UnitID{{"sub", "test_new"}}, nil, without},
		{"a file it ran changed", nil, map[string]bool{"sub/calc.toy": true}, now},
		{"another file changed", nil, map[string]bool{"other.toy": true}, panics},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := CountedUnits(m, tc.dirty, tc.touched, now); !maps.Equal(got, tc.want) {
				t.Errorf("CountedUnits = %v, want %v", got, tc.want)
			}
		})
	}
}
