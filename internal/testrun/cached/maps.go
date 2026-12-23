// Package cached is the test run port's caching adapter (#1597): it keeps the
// coverage maps it answered and runs only the units a kept map leaves stale.
package cached

import (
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
// lines.
type Maps struct {
	Inner Runs
	Kept  Store
	Scan  func(q testrun.MapQ) (Scanned, string)
	Log   func(msg string, args ...any)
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
	var kept covcache.Cache // not read if all
	if !all {
		var stale Staleness
		kept, stale = RefreshBase(m.Kept, m.Log, q.Root, s.Now, func(from covcache.Cache) (left Staleness) {
			left.Units, left.By, left.Every = covcache.StaleWith(from, s.Now, s.Dir, s.Standing, s.Conversions) // an unseen file through standing lines (#920)
			return left
		})
		all = stale.Every
		only = append(only, stale.Units...)
		for _, k := range []string{"by_func", "by_dir", "by_test", "by_unseen", "by_decl", "by_conv", "whole_pkgs"} {
			if stale.By[k] > 0 {
				causes = append(causes, k, stale.By[k])
			}
		}
	}
	if !all && len(only) == 0 {
		moved := covcache.Moved(kept.Map, kept.Tree, s.Now)
		_ = m.Kept.Save(q.Root, covcache.Cache{Tree: s.Now, Map: moved}) // the map of now: of HEAD if clean (#194)
		return testrun.MapA{Map: moved}
	}
	// Each map run logs one "coverage map" line (#532): in full or only the
	// stale units, how many ran and how many the map holds, from todd's own
	// values, and the stale entries by cause; a hit above runs nothing and
	// logs none.
	kind := "stale"
	if all {
		only, kind = nil, "full"
	}
	a := m.Inner.Units(q.Root, q.Files, only)
	if a.Problem != "" {
		m.Log("coverage map", append([]any{"ms", time.Since(start).Milliseconds(), "cached", kind, "units", 0, "total", 0, "timed_out", a.TimedOut, "problem", a.Problem}, causes...)...)
		return testrun.MapA{TimedOut: a.TimedOut, Problem: a.Problem}
	}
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
	return a
}
