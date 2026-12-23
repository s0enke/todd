package result

import (
	"slices"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// choice is what the check of a production edit runs and the map that says
// so (#1768, Q140).
type choice struct {
	units     []lang.Unit    // the affected units: empty for none, nil for all
	from      covcache.Cache // the map they are affected against: the other units' results are its own
	lastGreen int            // how many units the last green's map has
	wide      bool           // the gate is open
	dir       string         // a copy of the project with the edit that no test ran in; the caller removes it
}

// choose picks the affected units of an edit that sets files in root: those
// against the last green's map, or, its gate open, against the proven map
// that asks for the fewest, if it asks for fewer. The gate is open if the
// last green's are more than 1 in 100 of its map's units. A proven map asks
// for whole top-level tests. The log says what each map that can answer
// asks for.
func choose(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string) (ch choice, problem string) {
	dir, problem := runner.ShadowWith(vcs, root, files, runner.VendorOf(l)...)
	if problem != "" {
		return choice{}, problem
	}
	ch.dir = dir
	from, known := base.Map(root)
	ch.from = from
	ch.lastGreen = len(from.Map.Units)
	affected := affectedBy(vcs, l, c, root, dir)
	if known { // else every unit
		ch.units = affected(from)
	}
	greenAsks := weight(ch.units, from.Map)
	ch.wide = isWide(greenAsks, ch.lastGreen)
	gate, picked, proven := "closed", "last-green", []int{}
	if ch.wide {
		gate = "open"
		fewest := greenAsks
		for _, p := range covcache.Proven(root) {
			units := affected(p)
			if units == nil {
				continue // it cannot answer, such as one of another environment
			}
			units = topTests(units)
			asks := weight(units, p.Map)
			proven = append(proven, asks)
			if asks < fewest {
				fewest, picked = asks, "proven"
				ch.units, ch.from = units, p
			}
		}
	}
	c.LogLine("affected choice", "gate", gate, "picked", picked, "last_green", greenAsks, "proven", proven)
	return ch, ""
}

// topTests are the top-level tests of units, each once, and the packages
// among them. A proven map may not know a data set that its run did not
// reach, such as one behind a panic: only the whole test runs it (Q140).
func topTests(units []lang.Unit) []lang.Unit {
	tops := []lang.Unit{} // none is not all
	for _, u := range units {
		top := lang.Unit{Package: u.Package, Test: lang.TopTest(u.Test)}
		if !slices.ContainsFunc(tops, func(a lang.Unit) bool { return covers(a, top) }) {
			tops = append(tops, top)
		}
	}
	return tops
}

// isWide says whether a run that asks for asks units is wide, the gate open:
// more than 1 in 100 of those of the last green's map.
func isWide(asks, lastGreen int) bool {
	return asks*100 > lastGreen
}
