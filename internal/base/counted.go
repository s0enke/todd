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
	var named []lang.UnitID
	for _, test := range dirty {
		named = append(named, lang.UnitID{"", test})
	}
	return CountedUnits(m, named, touched, units)
}

// CountedUnits is Counted with the dirty tests as units (#1207): a dirty
// test keeps only its own unit's failure counting, or, with its package
// unknown (""), the failures of the units of its name.
func CountedUnits(m lang.CoverageMap, dirty []lang.UnitID, touched map[string]bool, units map[lang.UnitID]bool) map[lang.UnitID]bool {
	counted := maps.Clone(units)
	for _, u := range m.Units {
		ranTouched := len(u.Ran) == 0 && len(touched) > 0 || slices.ContainsFunc(u.Ran, func(b lang.Block) bool { return touched[b.File] })
		own := slices.ContainsFunc(dirty, func(d lang.UnitID) bool { return d[1] == u.Test && (d[0] == u.Package || d[0] == "") })
		if u.Failed && !own && !ranTouched {
			delete(counted, lang.UnitID{u.Package, u.Test})
		}
	}
	return counted
}
