package base

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

func TestCounted(t *testing.T) {
	m := lang.CoverageMap{Units: []lang.Unit{
		{Package: ".", Test: "test_old", Failed: true, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 2}}},
		{Package: ".", Test: "test_passed", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 2}}},
	}}
	now := map[lang.UnitID]bool{{".", "test_old"}: false, {".", "test_passed"}: false, {".", "test_new"}: true}
	without := map[lang.UnitID]bool{{".", "test_passed"}: false, {".", "test_new"}: true}
	for _, tc := range []struct {
		name    string
		dirty   []string
		touched map[string]bool
		want    map[lang.UnitID]bool
	}{
		{"untouched: a pre-existing failure, the broken test counts", nil, nil, without},
		{"its test file changed", []string{"test_old"}, nil, now},
		{"a file it ran changed", nil, map[string]bool{"calc.toy": true}, now},
		{"another file changed", nil, map[string]bool{"other.toy": true}, without},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := func() map[lang.UnitID]bool {
				var named []lang.UnitID
				for _, test := range tc.dirty {
					named = append(named, lang.UnitID{"", test})
				}
				return CountedUnits(m, named, tc.touched, now)
			}(); !maps.Equal(got, tc.want) {
				t.Errorf("Counted = %v, want %v", got, tc.want)
			}
		})
	}
}
