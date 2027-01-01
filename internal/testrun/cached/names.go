package cached

import (
	"maps"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/savedby"
	"github.com/s0enke/todd/internal/testrun"
)

// storedByUnits are the stored results of the names of q whose units each have
// one for q's tree, from any run of it (#1077), whose they are for each of
// those names (#2084), those names, and the rest. A units run builds only its
// own packages, so no name is taken, and the tree is not scanned, unless a run
// by name saw the whole tree build (Q88). A confirmation run takes none (Q89),
// and a name of no unit is not taken.
func (c Check) storedByUnits(q testrun.NamedQ) (known map[lang.UnitID]bool, whose []savedby.Clone, taken, rest []string) {
	known = map[lang.UnitID]bool{}
	if q.UnitsOf == nil || c.Confirm {
		return known, nil, nil, q.Names
	}
	store := c.open()
	if _, built := store.Get(q.Files, buildsKey); !built {
		return known, nil, nil, q.Names
	}
	unitsOf := q.UnitsOf()
	for _, n := range q.Names {
		stored, missing := map[lang.UnitID]bool{}, false
		var parts []savedby.Clone
		for _, id := range unitsOf[n] {
			o, by, _ := store.GetFrom(q.Files, unitKey(id))
			if passed, ok := o.Units[id]; ok {
				stored[id] = passed
				parts = append(parts, by)
			} else {
				missing = true
			}
		}
		if missing || len(stored) == 0 {
			rest = append(rest, n)
			continue
		}
		taken, whose = append(taken, n), append(whose, savedby.Joined(parts))
		maps.Copy(known, stored)
	}
	return known, whose, taken, rest
}

// storedByName are the units that runs by name stored for q's tree under names
// (Q88, #595), whose each stored run is (#2084), and the names without one. A
// confirmation run takes none (Q89); another root takes them too (#1592).
func (c Check) storedByName(q testrun.NamedQ, names []string) (known map[lang.UnitID]bool, whose []savedby.Clone, rest []string) {
	known = map[lang.UnitID]bool{}
	if c.Confirm {
		return known, nil, names
	}
	store := c.open()
	for _, n := range names {
		o, by, ok := store.GetFrom(q.Files, nameKey(n))
		if ok {
			whose = append(whose, by)
		} else {
			rest = append(rest, n)
		}
		maps.Copy(known, o.Units)
	}
	return known, whose, rest
}

// emitNamed emits the hits or the miss of a question about names, of which runs
// are left to run (#698): whose has one clone for each hit (#2084). It emits
// nothing without a store or a name.
func (c Check) emitNamed(names, runs int, whose ...savedby.Clone) {
	if names == 0 || c.open() == nil {
		return
	}
	if len(whose) > 0 {
		c.Events.Emit(domainevent.StoreHits{Store: "named tests", Hits: whose, Runs: runs})
	} else {
		c.Events.Emit(domainevent.StoreMissOfTests{Store: "named tests", Runs: runs})
	}
}

// putNamed stores a, a run's answer to q, for q's tree: that every package
// builds, if it showed that (#1077), and of a green or red run the units of
// each name that gave some (#595) and each unit's result, as Put does (#1040).
// A run that timed out or did not start stores nothing.
func (c Check) putNamed(q testrun.NamedQ, a testrun.NamedA) {
	if a.TimedOut || a.Problem != "" {
		return
	}
	store := c.open()
	if a.Builds {
		store.Put(q.Files, buildsKey, outcomes.Outcome{Result: lang.Green})
	}
	if a.Cause != "" {
		return
	}
	for _, n := range q.Names {
		if own := ofName(a.Units, n); len(own) > 0 {
			store.Put(q.Files, nameKey(n), outcomes.Outcome{Result: settled(own), Units: own})
		}
	}
	for id, passed := range a.Units {
		result := map[lang.UnitID]bool{id: passed}
		store.Put(q.Files, unitKey(id), outcomes.Outcome{Result: settled(result), Units: result})
	}
}

// nameKey is a name's key in the store: the units a run of it gave on the
// tree, in any package, its data sets too.
func nameKey(name string) outcomes.Command {
	return func(func([]lang.Unit) time.Duration) []string { return []string{"named", name} }
}

// buildsKey is the key in the store of "every package of the tree builds"
// (#1077): only a run by name, which builds them all, writes it.
func buildsKey(func([]lang.Unit) time.Duration) []string { return []string{"builds"} }

// ofName are the units of results that a run of the test name gave.
func ofName(results map[lang.UnitID]bool, name string) map[lang.UnitID]bool {
	own := map[lang.UnitID]bool{}
	for id, passed := range results {
		if id[1] == name || strings.HasPrefix(id[1], name+"/") {
			own[id] = passed
		}
	}
	return own
}

// open is the outcome store of the check, nil if nothing is kept.
func (c Check) open() *outcomes.Check {
	if c.Store == nil {
		return nil
	}
	return c.Store()
}
