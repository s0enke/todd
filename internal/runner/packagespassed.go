package runner

import (
	"slices"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/savedby"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// PackagesPassed are the stored passes, for the tree with files set, of the
// tests cov has for the whole-package units of units (#415), and the units
// left to run. A stored pass means the package built on that tree and that
// test passed there; it says nothing of the package's other tests, so the
// package's own unit gets no result. A package with no stored pass, a named
// unit and every unit of a confirmation run (Q89) are left to run.
func PackagesPassed(vcs vcs.VCS, c Config, files map[string]string, units []lang.Unit, cov lang.CoverageMap) (passed map[lang.UnitID]bool, rest []lang.Unit) {
	check := CacheOf(vcs, c)
	check.Log = func(string, ...any) {} // the package pass logs its own line
	passed = map[lang.UnitID]bool{}
	var hits []savedby.Clone // one for each package
	rest = slices.DeleteFunc(slices.Clone(units), func(u lang.Unit) bool {
		if u.Test != "" {
			return false
		}
		own := slices.DeleteFunc(slices.Clone(cov.Units), func(t lang.Unit) bool { return t.Package != u.Package })
		known, whose, _ := check.TakeFrom(testrun.UnitsQ{Root: check.Root, Files: files, Units: own})
		var passes []savedby.Clone
		for id, ok := range known {
			if ok {
				passed[id] = true
				passes = append(passes, whose[id])
			}
		}
		if len(passes) == 0 {
			return false
		}
		hits = append(hits, savedby.Joined(passes))
		return true
	})
	if len(hits) > 0 {
		c.LogLine("store hit", append([]any{"store", "package pass", "hits", len(hits), "runs", len(rest)}, savedby.Counted(hits...)...)...) // the hit rate (#698)
	}
	return passed, rest
}
