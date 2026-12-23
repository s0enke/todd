package result

import (
	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// choice is what the check of a production edit runs and the map that says
// so (#1768, Q140).
type choice struct {
	units     []lang.Unit            // the affected units: empty for none, nil for all
	from      covcache.Cache         // the map they are affected against: the other units' results are its own
	lastGreen int                    // how many units the last green's map has
	wide      bool                   // the gate is open
	dir       string                 // a copy of the project with the edit that no test ran in; the caller removes it
	list      func() ([]byte, error) // dir's package listing
}

// choose picks the affected units of an edit that sets files in root: those
// against the last green's map, or, its gate open, against the proven map
// that asks for the fewest, if it asks for fewer. The gate is open if the
// last green's are more than 1 in 100 of its map's units. The log says what
// each map asks for.
func choose(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string) (ch choice, problem string) {
	dir, problem := runner.ShadowWith(vcs, root, files, runner.VendorOf(l)...)
	if problem != "" {
		return choice{}, problem
	}
	ch.dir = dir
	from, known := base.Map(root)
	ch.from = from
	ch.lastGreen = len(from.Map.Units)
	ch.list = listing(l, c, dir)
	_, affected := affectedIn(vcs, l, c, root, dir, ch.list)
	if known { // else every unit
		ch.units = affected(from)
	}
	lastGreen := weight(ch.units, from.Map)
	ch.wide = isWide(lastGreen, ch.lastGreen)
	gate, picked, proven := "closed", "last-green", []int{}
	if ch.wide {
		gate = "open"
		best := lastGreen
		for _, p := range covcache.Proven(root) {
			units := affected(p)
			if units == nil {
				continue // it cannot answer, such as one of another environment
			}
			asks := weight(units, p.Map)
			proven = append(proven, asks)
			if asks < best {
				best, picked = asks, "proven"
				ch.units, ch.from = units, p
			}
		}
	}
	c.LogLine("affected choice", "gate", gate, "picked", picked, "last_green", lastGreen, "proven", proven)
	return ch, ""
}

// isWide says whether a run that asks for asks units is wide, the gate open:
// more than 1 in 100 of those of the last green's map.
func isWide(asks, lastGreen int) bool {
	return asks*100 > lastGreen
}
