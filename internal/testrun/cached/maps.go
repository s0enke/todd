// Package cached is the test run port's caching adapter (#1597): it keeps the
// coverage maps it answered and runs only the units a kept map leaves stale.
package cached

import (
	"maps"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// Runs runs units of root with files set, every unit if only is nil, with
// coverage. Its answer's map holds the units it ran, no others.
type Runs interface {
	Units(root string, files map[string]string, only []lang.Unit) testrun.MapA
}

// Scanned is a tree as the staleness rules read it: its scan, the dir its
// lines are read from, and the language's answers about its lines, nil if it
// has none.
type Scanned struct {
	Now         covcache.Tree
	Dir         string
	Standing    func([]lang.Line) (map[lang.Line]lang.Stand, error)
	Conversions func([]lang.Line) ([]lang.Line, error)
}

// Maps answers for the coverage map of a tree from the map in Kept it is
// nearest to (#145): Inner runs only the units that map leaves stale. Scan
// reads the tree asked for, or says why it cannot, and Log takes the metrics
// lines. Stored gives those of units that have a stored result for the tree
// asked for, with whether each passed; nil: none has.
type Maps struct {
	Inner  Runs
	Kept   Store
	Stored func(q testrun.MapQ, units []lang.Unit) map[lang.UnitID]bool
	Scan   func(q testrun.MapQ) (Scanned, string)
	Log    func(msg string, args ...any)
}

// taken are the units asked beside the map that need no run (#1476): each
// has a stored pass for the tree and an entry in kept that is not failed,
// and no other unit of the run, asked or stale, runs it anyway.
func (m Maps) taken(q testrun.MapQ, kept lang.CoverageMap, stale []lang.Unit) map[lang.UnitID]bool {
	if m.Stored == nil {
		return nil
	}
	mapped := map[lang.UnitID]bool{}
	for _, u := range kept.Units {
		mapped[lang.UnitID{u.Package, u.Test}] = !u.Failed
	}
	var fresh []lang.Unit
	for _, u := range q.Also {
		covers := func(a lang.Unit) bool { return covcache.Covers(a, u) }
		wider := func(a lang.Unit) bool { return a.Test != u.Test && covers(a) }
		if mapped[lang.UnitID{u.Package, u.Test}] && !slices.ContainsFunc(stale, covers) && !slices.ContainsFunc(q.Also, wider) {
			fresh = append(fresh, u)
		}
	}
	known := m.Stored(q, fresh)
	maps.DeleteFunc(known, func(_ lang.UnitID, passed bool) bool { return !passed })
	return known
}

// withTaken is ran and the taken units it lacks, as m, the tree's map, has
// them.
func withTaken(ran []lang.Unit, m lang.CoverageMap, taken map[lang.UnitID]bool) []lang.Unit {
	for _, u := range m.Units {
		id := lang.UnitID{u.Package, u.Test}
		if taken[id] && !slices.ContainsFunc(ran, func(r lang.Unit) bool { return lang.UnitID{r.Package, r.Test} == id }) {
			ran = append(ran, u)
		}
	}
	return ran
}

// setPassingTimes gives each failed one of units the times of a passing run
// (#1458): kept's, zero if kept has none, as when every unit was asked for,
// since a failure may come early. One that its limit cut takes at least that
// long: its time is the limit, so the next run of it may go on longer.
func setPassingTimes(units []lang.Unit, kept lang.CoverageMap) {
	was := map[lang.UnitID]lang.Unit{}
	for _, u := range kept.Units {
		was[lang.UnitID{u.Package, u.Test}] = u
	}
	for i, u := range units {
		if u.Failed {
			k := was[lang.UnitID{u.Package, u.Test}]
			units[i].Elapsed, units[i].CPU = k.Elapsed, k.CPU
			if u.Limit != 0 && u.Elapsed >= u.Limit {
				units[i].Elapsed = u.Limit
			}
		}
	}
}

// setKeptTimes gives each of units its time in kept, from which its limit
// comes (#1458): a test with data sets the sum of theirs, none if one has
// none. A unit kept lacks keeps its own. A package listed whole gets none:
// the run gives its tests no limit of their own.
func setKeptTimes(units []lang.Unit, kept lang.CoverageMap) {
	for i, u := range units {
		if u.Test == "" {
			continue
		}
		var times []time.Duration
		for _, k := range kept.Units {
			if covcache.Covers(u, k) {
				times = append(times, k.Elapsed)
			}
		}
		if len(times) == 0 {
			continue
		}
		units[i].Elapsed = 0
		if !slices.Contains(times, 0) {
			for _, t := range times {
				units[i].Elapsed += t
			}
		}
	}
}

func (m Maps) Map(q testrun.MapQ) testrun.MapA {
	start := time.Now()
	s, problem := m.Scan(q)
	if problem != "" {
		return testrun.MapA{Problem: problem}
	}
	only := append([]lang.Unit(nil), q.Also...) // never the caller's array
	all := q.All
	// The stale entries by cause, for the coverage map line (#1015).
	var causes []any
	var kept covcache.Cache // not read if every unit is asked for
	var taken map[lang.UnitID]bool
	if !all {
		var stale staleness
		kept, stale = refreshBase(m.Kept, m.Log, q.Root, s.Now, func(from covcache.Cache) (left staleness) {
			left.units, left.by, left.every = covcache.StaleWith(from, s.Now, s.Dir, s.Standing, s.Conversions) // an unseen file through standing lines (#920)
			return left
		})
		all = stale.every
		if !all {
			taken = m.taken(q, kept.Map, stale.units)
		}
		if len(taken) > 0 {
			only = slices.DeleteFunc(only, func(u lang.Unit) bool { return taken[lang.UnitID{u.Package, u.Test}] })
			m.Log("store hit", "store", "tests", "hits", len(taken), "runs", len(only)) // the hit rate, as the plain run's (#698)
		}
		only = append(only, stale.units...)
		for _, k := range []string{"by_func", "by_dir", "by_test", "by_unseen", "by_decl", "by_conv", "whole_pkgs"} {
			if stale.by[k] > 0 {
				causes = append(causes, k, stale.by[k])
			}
		}
	}
	if !all && len(only) == 0 {
		moved := covcache.Moved(kept.Map, kept.Tree, s.Now)
		_ = m.Kept.Save(q.Root, covcache.Cache{Tree: s.Now, Map: moved}) // the map of now: of HEAD if clean (#194)
		return testrun.MapA{Map: moved, Ran: withTaken(nil, moved, taken)}
	}
	// Each map run logs one "coverage map" line (#532): in full or only the
	// stale units, how many ran and how many the map holds, from todd's own
	// values, and the stale entries by cause; a hit above runs nothing and
	// logs none.
	kind := "stale"
	if all {
		only, kind = nil, "full"
	}
	setKeptTimes(only, kept.Map)
	a := m.Inner.Units(q.Root, q.Files, only)
	if a.Problem != "" {
		m.Log("coverage map", append([]any{"ms", time.Since(start).Milliseconds(), "cached", kind, "units", 0, "total", 0, "timed_out", a.TimedOut, "problem", a.Problem}, causes...)...)
		return testrun.MapA{TimedOut: a.TimedOut, Problem: a.Problem}
	}
	setPassingTimes(a.Map.Units, kept.Map)
	setPassingTimes(a.Ran, kept.Map)
	if only != nil {
		var whole []string // packages re-run whole
		for _, u := range only {
			if u.Test == "" {
				whole = append(whole, u.Package)
			}
		}
		a.Map = covcache.Merge(covcache.Moved(covcache.Forget(kept.Map, only), kept.Tree, s.Now), a.Map, whole...) // a data set gone leaves the map (#227)
	}
	_ = m.Kept.Save(q.Root, covcache.Cache{Tree: s.Now, Map: a.Map}) // no cache: the next map is built in full
	m.Log("coverage map", append([]any{"ms", time.Since(start).Milliseconds(), "cached", kind, "units", len(a.Ran), "total", len(a.Map.Units), "timed_out", false}, causes...)...)
	a.Ran = withTaken(a.Ran, a.Map, taken)
	return a
}
