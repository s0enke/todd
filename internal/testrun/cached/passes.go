package cached

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// PassesStored is Inner with the passes of each run stored through Check: a
// pass is the tree's too (Q98); a failure may be a panic, which a units run
// tells.
type PassesStored struct {
	Inner Runs
	Check Check
}

func (p PassesStored) Units(root string, files map[string]string, only []lang.Unit) testrun.MapA {
	a := p.Inner.Units(root, files, only)
	passed := map[lang.UnitID]bool{}
	for _, u := range a.Ran { // none if a has a problem
		if !u.Failed {
			passed[lang.UnitID{u.Package, u.Test}] = true
		}
	}
	p.Check.Put(testrun.UnitsQ{Root: root, Files: files}, testrun.UnitsA{Results: passed})
	return a
}
