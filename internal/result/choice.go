package result

import (
	"os"
	"slices"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/savedby"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// choice is what the check of a production edit runs and the map that says
// so (#1768, Q140).
type choice struct {
	units     []lang.Unit    // the affected units: empty for none, nil for all
	from      covermap.Taken // the map they are affected against: the other units' results are its own
	lastGreen int            // how many units the last green's map has
	wide      bool           // the gate is open
	dir       string         // a copy of the project with the edit that no test ran in; the caller removes it
	missing   []lang.UnitID  // the data sets its run had no result for, once it ran (#2060)
}

// choose picks the affected units of an edit that sets files in root: those
// against the last green's map, or, its gate open, against the proven map
// that asks for the fewest, if it asks for fewer. It reads at most three
// proven maps, the nearest to the tree now (#2081). The gate is open if the
// last green's are more than 1 in 100 of its map's units. A proven map asks
// for whole top-level tests. The log says what each map that can answer
// asks for, and whose the picked one is (#2084). With a problem there is no
// choice, and no copy to remove.
func choose(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string) (ch choice, problem string) {
	dir, problem := runner.ShadowWith(vcs, root, files, runner.VendorOf(l)...)
	if problem != "" {
		return choice{}, problem
	}
	ch.dir = dir
	from, known := base.Map(kept, l, c, root)
	ch.from = from
	ch.lastGreen = len(from.Map.Units)
	affected, now, problem := affectedIn(kept, vcs, l, c, root, dir)
	if problem != "" {
		_ = os.RemoveAll(dir)
		return choice{}, problem
	}
	if known { // else every unit
		ch.from.SavedBy = savedby.Own // no clone shares its last green
		if ch.units, problem = runnableUnits(l, c, dir, from.Map.Packages, affected(from)); problem != "" {
			_ = os.RemoveAll(dir)
			return choice{}, problem
		}
	}
	greenAsks := covermap.Weight(ch.units, from.Map)
	ch.wide = covermap.Wide(greenAsks, ch.lastGreen)
	gate, picked, proven := "closed", "last-green", []int{}
	if ch.wide {
		gate = "open"
		fewest := greenAsks
		for _, p := range kept.NearestProven(root, now) { // at most three (#2081)
			units, problem := runnableUnits(l, c, dir, p.Map.Packages, affected(p))
			if problem != "" {
				_ = os.RemoveAll(dir)
				return choice{}, problem
			}
			if units == nil {
				continue // it cannot answer, such as one of another environment
			}
			units = topTests(units)
			asks := covermap.Weight(units, p.Map)
			proven = append(proven, asks)
			if asks < fewest {
				fewest, picked = asks, "proven"
				ch.units, ch.from = units, p
			}
		}
	}
	c.Emit(domainevent.AffectedUnitsChosen{Gate: gate, Picked: picked, LastGreen: greenAsks, Proven: proven, Clone: ch.from.SavedBy})
	return ch, ""
}

// topTests are the top-level tests of units, each once, and the packages
// among them. A proven map may not know a data set that its run did not
// reach, such as one behind a panic: only the whole test runs it (Q140).
func topTests(units []lang.Unit) []lang.Unit {
	tops := []lang.Unit{} // none is not all
	for _, u := range units {
		top := lang.Unit{Package: u.Package, Test: lang.TopTest(u.Test)}
		if !slices.ContainsFunc(tops, func(a lang.Unit) bool { return covermap.Covers(a, top) }) {
			tops = append(tops, top)
		}
	}
	return tops
}
