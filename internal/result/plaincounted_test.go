package result

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A unit Counted dropped that fails now counts again when it passes plainly
// at the base: its failure there came from coverage only (#118, #1514). One
// that fails plainly there, or has no plain result there (a timeout), stays
// dropped.
func TestPlainCounted(t *testing.T) {
	units := map[lang.UnitID]bool{{"a", "TestOld"}: false, {"a", "TestNew"}: true}
	counted := map[lang.UnitID]bool{{"a", "TestNew"}: true}
	for _, c := range []struct {
		name string
		at   map[lang.UnitID]bool
		want map[lang.UnitID]bool
	}{
		{"passes at base", map[lang.UnitID]bool{{"a", "TestOld"}: true}, map[lang.UnitID]bool{{"a", "TestOld"}: false, {"a", "TestNew"}: true}},
		{"fails at base", map[lang.UnitID]bool{{"a", "TestOld"}: false}, counted},
		{"no result at base", nil, counted},
	} {
		t.Run(c.name, func(t *testing.T) {
			var ran []lang.Unit
			got, problem := plainCounted(units, maps.Clone(counted), func(u []lang.Unit) (map[lang.UnitID]bool, string) {
				ran = u
				return c.at, ""
			})
			if problem != "" || !maps.Equal(got, c.want) {
				t.Errorf("got %v %q, want %v", got, problem, c.want)
			}
			if len(ran) != 1 || ran[0].Package != "a" || ran[0].Test != "TestOld" {
				t.Errorf("ran %v at the base, want a TestOld", ran)
			}
		})
	}
}

// With no dropped unit that fails now, nothing runs at the base; a run there
// that can't tell is the problem (#1514).
func TestPlainCountedNoRun(t *testing.T) {
	counted := map[lang.UnitID]bool{{"a", "TestNew"}: true}
	units := map[lang.UnitID]bool{{"a", "TestOld"}: true, {"a", "TestNew"}: true}
	got, problem := plainCounted(units, maps.Clone(counted), func([]lang.Unit) (map[lang.UnitID]bool, string) {
		t.Error("ran at the base")
		return nil, ""
	})
	if problem != "" || !maps.Equal(got, counted) {
		t.Errorf("got %v %q, want %v", got, problem, counted)
	}
	units[lang.UnitID{"a", "TestOld"}] = false
	if _, problem := plainCounted(units, maps.Clone(counted), func([]lang.Unit) (map[lang.UnitID]bool, string) {
		return nil, "no tree"
	}); problem != "no tree" {
		t.Errorf("problem %q, want no tree", problem)
	}
}
