package cached

import (
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
	"github.com/s0enke/todd/internal/testrun"
)

// Maps is Inner with the maps it answered kept (#145): for the map of a
// tree it asks Inner only for the units the nearest kept map is stale
// for, merges the answer in and saves the result as the latest map.
type Maps struct {
	Inner testrun.Maps
	Kept  Store
	Scan  func(testrun.MapQ) (Scanned, string)
	Log   func(msg string, args ...any)
}

func (c Maps) Map(q testrun.MapQ) testrun.MapA {
	if q.Only != nil {
		return c.Inner.Map(q) // some units' coverage: no map of the tree, none kept
	}
	start := time.Now()
	s, problem := c.Scan(q)
	if problem != "" {
		return testrun.MapA{Problem: problem}
	}
	now, all := s.Now, q.All
	kept, _ := c.Kept.Nearest(q.Root, now)      // none yet: StaleThrough says every unit
	only := append([]lang.Unit(nil), q.Also...) // never the caller's array
	// The stale entries by cause, for the coverage map line (#1015).
	var causes []any
	if !all {
		stale, by, every := staleness.StaleWith(kept, now, s.Dir, s.Standing, s.Conversions) // an unseen file through standing lines (#920)
		all = every
		only = append(only, stale...)
		for _, k := range []string{"by_func", "by_dir", "by_test", "by_unseen", "by_decl", "by_conv", "whole_pkgs"} {
			if by[k] > 0 {
				causes = append(causes, k, by[k])
			}
		}
	}
	if !all && len(only) == 0 {
		m := staleness.Moved(kept.Map, kept.Of, now)
		_ = c.Kept.Save(q.Root, covermap.Taken{Of: now, Map: m}) // the map of now: of HEAD if clean (#194)
		return testrun.MapA{Map: m}
	}
	// Each map run logs one "coverage map" line (#532): in full or only the
	// stale units, how many ran and how many the map holds, from todd's own
	// values, and the stale entries by cause; a hit above runs nothing and
	// logs none.
	kind := "stale"
	if all {
		only, kind = nil, "full"
	}
	a := c.Inner.Map(testrun.MapQ{Root: q.Root, Files: q.Files, Only: only})
	if a.Problem != "" {
		c.Log("coverage map", append([]any{"ms", time.Since(start).Milliseconds(), "cached", kind, "units", 0, "total", 0, "timed_out", a.TimedOut, "problem", a.Problem}, causes...)...)
		return testrun.MapA{TimedOut: a.TimedOut, Problem: a.Problem}
	}
	cov := a.Map
	if only != nil {
		var whole []string // packages re-run whole
		for _, u := range only {
			if u.Test == "" {
				whole = append(whole, u.Package)
			}
		}
		cov = covermap.Merge(staleness.Moved(covermap.Forget(kept.Map, only), kept.Of, now), cov, whole...) // a data set gone leaves the map (#227)
	}
	_ = c.Kept.Save(q.Root, covermap.Taken{Of: now, Map: cov}) // no cache: the next map is built in full
	c.Log("coverage map", append([]any{"ms", time.Since(start).Milliseconds(), "cached", kind, "units", len(a.Ran), "total", len(cov.Units), "timed_out", false}, causes...)...)
	return testrun.MapA{Map: cov, Ran: a.Ran}
}

// Scanned is a tree as the map rules read it: its scan, a copy of it to
// read lines from, and the language's answers about its lines.
type Scanned struct {
	Now         covermap.Tree
	Dir         string
	Standing    func([]lang.Line) (map[lang.Line]lang.Stand, error)
	Conversions func([]lang.Line) ([]lang.Line, error)
}

// Runs is the coverage run the adapter asks: the coverage of only in the
// tree of root with files set, of every unit if only is nil.
type Runs interface {
	Units(root string, files map[string]string, only []lang.Unit) testrun.MapA
}

// Store is where the adapter keeps its maps, by root: in files, or in
// memory in a unit test.
type Store interface {
	Nearest(root string, now covermap.Tree) (covermap.Taken, bool)
	Save(root string, c covermap.Taken) error
}
