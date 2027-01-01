package cached

import (
	"slices"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/savedby"
	"github.com/s0enke/todd/internal/testrun"
)

// PackagePasses answers for whole packages from the passes of their tests that
// Check has stored.
type PackagePasses struct {
	Check Check
}

// Passes leaves to run a package with no stored pass, a named unit, and every
// unit of a confirmation run (Q89). It logs one hit or one miss (#698),
// nothing if it looked for no package.
func (p PackagePasses) Passes(q testrun.PassesQ) testrun.PassesA {
	a := testrun.PassesA{Passed: map[lang.UnitID]bool{}, Rest: q.Units}
	tree := testrun.UnitsQ{Root: q.Root, Files: q.Files}
	store := p.Check.store(tree)
	if store == nil || p.Check.Confirm {
		return a
	}
	looked := false
	var hits []savedby.Clone // one for each package
	a.Rest = slices.DeleteFunc(slices.Clone(q.Units), func(u lang.Unit) bool {
		if u.Test != "" {
			return false
		}
		looked = true
		var passes []savedby.Clone
		for _, t := range q.Tests {
			if t.Package != u.Package || t.Test == "" {
				continue
			}
			id := lang.UnitID{t.Package, t.Test}
			if whose, passed, _ := storedResult(store, tree, id); passed {
				a.Passed[id] = true
				passes = append(passes, whose)
			}
		}
		if len(passes) == 0 {
			return false
		}
		hits = append(hits, savedby.Joined(passes))
		return true
	})
	if len(hits) > 0 {
		p.Check.Events.Emit(domainevent.StoreHits{Store: "package pass", Hits: hits, Runs: len(a.Rest)})
	} else if looked {
		p.Check.Events.Emit(domainevent.StoreMissOfTests{Store: "package pass", Runs: len(a.Rest)})
	}
	return a
}
