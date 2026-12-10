package base

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

func TestSettled(t *testing.T) {
	old := map[lang.UnitID]bool{{".", "test_old"}: false, {".", "test_new"}: true}
	passing := map[lang.UnitID]bool{{".", "test_new"}: true}
	for _, tc := range []struct {
		name           string
		r              lang.Result
		in             string
		units, counted map[lang.UnitID]bool
		want           lang.Result
		cause          string
	}{
		{"red only from a pre-existing failure", lang.Red, "", old, passing, lang.Green, ""},
		{"red from a counted failure", lang.Red, "", old, old, lang.Red, ""},
		{"red with no unit's result", lang.Red, "", nil, nil, lang.Red, ""},
		{"amber is no test's result", lang.Amber, "panic", old, passing, lang.Amber, "panic"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, cause := Settled(tc.r, tc.in, tc.units, tc.counted)
			if r != tc.want || cause != tc.cause {
				t.Errorf("Settled = %v %q, want %v %q", r, cause, tc.want, tc.cause)
			}
		})
	}
}
