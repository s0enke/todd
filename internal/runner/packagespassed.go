package runner

import (
	"slices"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/toddignore"
)

// PackagesPassed are the stored passes, for the tree with files set, of the
// tests cov has for the whole-package units of units (#415), and the units
// left to run. A stored pass means the package built on that tree and that
// test passed there; it says nothing of the package's other tests, so the
// package's own unit gets no result. A package with no stored pass, a named
// unit and every unit of a confirmation run (Q89) are left to run.
func PackagesPassed(c Config, files map[string]string, units []lang.Unit, cov lang.CoverageMap) (passed map[lang.UnitID]bool, rest []lang.Unit) {
	store := c.Outcomes.Start(toddignore.VCS, c)
	passed = map[lang.UnitID]bool{}
	hits := 0
	rest = slices.DeleteFunc(slices.Clone(units), func(u lang.Unit) bool {
		if c.Confirm || u.Test != "" {
			return false
		}
		found := false
		for _, t := range cov.Units {
			if t.Package != u.Package {
				continue
			}
			key := lang.UnitID{t.Package, t.Test}
			if o, _ := store.Get(files, unitCommand(key)); o.Units[key] {
				passed[key], found = true, true
			}
		}
		if found {
			hits++
		}
		return found
	})
	if hits > 0 {
		c.LogLine("store hit", "store", "package pass", "hits", hits, "runs", len(rest)) // the hit rate (#698)
	}
	return passed, rest
}
