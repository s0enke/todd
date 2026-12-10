package base

import (
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// Counted are units, a run's results by (package, test), without the
// pre-existing failures (#561): the units that failed in m, the map of the
// last green or T0, that no change touches, neither as a dirty test (dirty,
// by name) nor through a file they ran in m (touched). A unit that passed in
// m and fails now is broken, and counts (ADR 0008). One that ran no code
// in m (a panic writes no coverage) ran everything, as covcache has it.
func Counted(m lang.CoverageMap, dirty []string, touched map[string]bool, units map[lang.UnitID]bool) map[lang.UnitID]bool {
	counted := maps.Clone(units)
	for _, u := range m.Units {
		ranTouched := len(u.Ran) == 0 && len(touched) > 0 || slices.ContainsFunc(u.Ran, func(b lang.Block) bool { return touched[b.File] })
		if u.Failed && !slices.Contains(dirty, u.Test) && !ranTouched {
			delete(counted, lang.UnitID{u.Package, u.Test})
		}
	}
	return counted
}
