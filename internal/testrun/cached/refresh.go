package cached

import (
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/logfile"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// leftStale is what a map leaves to run again for a tree, as
// staleness.StaleLinked says it.
type leftStale struct {
	units []lang.Unit
	by    map[string]int
	every bool
	order staleness.Reorder // what the edges of the map say (#2233)
}

// size is how many units of from's map a run of s asks for.
func (s leftStale) size(from covermap.Taken) int {
	if !s.every && len(s.units) == 0 {
		return 0 // no units are none here, not all
	}
	return covermap.Weight(s.units, from.Map)
}

// Store keeps the coverage maps of the project at root: Nearest is the kept
// map with the fewest changed files to now, false if there is none, Save
// keeps c as the latest map, and NearestProven are the proven maps nearest to
// now, at most three, newest first (Q140, #2081).
type Store interface {
	Nearest(root string, now covermap.Tree) (covermap.Taken, bool)
	Save(root string, c covermap.Taken) error
	NearestProven(root string, now covermap.Tree) []covermap.Taken
}

// logged hears each domain event as its line in the log, until the callers of
// refreshBase hand in an Emitter (#2357).
type logged func(msg string, args ...any)

func (l logged) Emit(e domainevent.Event) {
	msg, args := logfile.EventLine(e)
	l(msg, args...)
}

// refreshBase is refreshStart for a caller with a log.
func refreshBase(maps Store, log func(msg string, args ...any), root string, now covermap.Tree, staleOf func(covermap.Taken) leftStale) (from covermap.Taken, stale leftStale) {
	return refreshStart(maps, logged(log), root, now, staleOf)
}

// refreshStart is the map the coverage map refresh of now starts from, and
// what it leaves stale: the nearest kept map of root or, its gate open, the
// proven map with the fewest stale units, if it has fewer (#1769, Q140). A
// proven map that notes a missing data set is not taken (#2060). The gate is open if the kept map's are more than 1 in 100 of its units. The
// event says how many each map leaves and the time from the start of the first
// stale read to the event (#1964); none if the kept map leaves none.
// Without a kept map every unit is stale and no proven map is read.
func refreshStart(maps Store, events domainevent.Emitter, root string, now covermap.Tree, staleOf func(covermap.Taken) leftStale) (from covermap.Taken, stale leftStale) {
	from, _ = maps.Nearest(root, now) // none yet: every unit is stale
	start := time.Now()
	stale = staleOf(from)
	kept := stale.size(from)
	if kept == 0 {
		return from, stale
	}
	gate, picked, proven := "closed", "kept", []int{}
	if covermap.Wide(kept, len(from.Map.Units)) {
		gate = "open"
		fewest := kept
		for _, p := range maps.NearestProven(root, now) {
			if len(p.Missing) > 0 {
				continue // the refreshed map has no notes: a data set still missing would be lost (#2060)
			}
			s := staleOf(p)
			if s.every {
				continue // it cannot answer, such as one of another environment
			}
			n := s.size(p)
			proven = append(proven, n)
			if n < fewest {
				fewest, picked = n, "proven"
				from, stale = p, s
			}
		}
	}
	events.Emit(domainevent.MapRefreshed{Took: time.Since(start), Gate: gate, Picked: picked, Kept: kept, Proven: proven, Clone: from.SavedBy})
	return from, stale
}
