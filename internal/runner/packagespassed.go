package runner

import (
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// PackagesPassed are the whole-package units of units that take a pass from
// the store for the tree with files set (#415), and the units left to run.
// A stored pass of any test cov has for the package means it built on that
// tree and a test of it passed there; stored fails of all of them are no
// pass. A named unit, a package cov has no stored pass for and every unit
// of a confirmation run (Q89) are left to run.
func PackagesPassed(c Config, files map[string]string, units []lang.Unit, cov lang.CoverageMap) (passed map[lang.UnitID]bool, rest []lang.Unit) {
	store := c.Outcomes.Start(c)
	stored := func(u lang.Unit) bool {
		key := lang.UnitID{u.Package, u.Test}
		o, _ := store.Get(files, unitCommand(key))
		return o.Units[key]
	}
	passed = map[lang.UnitID]bool{}
	rest = slices.DeleteFunc(slices.Clone(units), func(u lang.Unit) bool {
		take := !c.Confirm && u.Test == "" && slices.ContainsFunc(cov.Units, func(t lang.Unit) bool { return t.Package == u.Package && stored(t) })
		if take {
			passed[lang.UnitID{u.Package, ""}] = true
		}
		return take
	})
	if len(passed) > 0 {
		c.LogLine("store hit", "store", "package pass", "hits", len(passed), "runs", len(rest)) // the hit rate (#698)
	}
	return passed, rest
}
