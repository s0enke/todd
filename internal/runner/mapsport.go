package runner

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/cached"
	cachedpkg "github.com/s0enke/todd/internal/testrun/cached"
	"github.com/s0enke/todd/internal/vcs"
)

// Maps is the test run port's coverage map as todd wires it (#1597): the
// caching adapter over the one that stores each run's passes over the plain
// run, each question in its own shadow copy.
func Maps(vcs vcs.VCS, l lang.Language, c Config) testrun.Maps { return wiredMaps{vcs, l, c} }

type wiredMaps struct {
	vcs vcs.VCS
	l   lang.Language
	c   Config
}

func (w wiredMaps) Map(q testrun.MapQ) testrun.MapA {
	shadow, problem := ShadowWith(w.vcs, q.Root, q.Files, VendorOf(w.l)...)
	if problem != "" {
		return testrun.MapA{Problem: problem}
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	a, _ := mapIn(w.vcs, w.l, w.c, shadow, q)
	return a
}

// mapIn answers q in shadow, a copy of q's tree that no test ran in yet and
// that the caller removes. now is the tree it scanned there.
func mapIn(vcs vcs.VCS, l lang.Language, c Config, shadow string, q testrun.MapQ) (a testrun.MapA, now covcache.Tree) {
	a = cached.Maps{
		Inner: passesStored{plainMaps{l, c, shadow}, vcs, c},
		Kept:  mapFiles{},
		Scan: func(q testrun.MapQ) (cached.Scanned, string) {
			var err error
			if now, err = covcache.Scan(vcs, shadow, l); err != nil {
				return cached.Scanned{}, "todd could not read the shadow copy (" + err.Error() + ")"
			}
			now.Environment = MapEnvironment(l, c, q.Root) // another environment's map is stale (#967, #1786)
			return cached.Scanned{Now: now, Dir: shadow, Standing: Standing(vcs, l, c, q.Root, q.Files), Conversions: Conversions(vcs, l, c, q.Root, q.Files)}, ""
		},
		Log: c.LogLine,
	}.Map(q)
	return a, now
}

// plainMaps is the coverage run with nothing kept: each unit asked for runs
// alone with coverage in dir, a shadow copy of the tree.
type plainMaps struct {
	l   lang.Language
	c   Config
	dir string
}

func (p plainMaps) Units(_ string, _ map[string]string, only []lang.Unit) testrun.MapA {
	werr, timedOut, err, cov, perr := CoverageUnits(p.l, p.c, only, p.dir)
	if err := errors.Join(werr, err, perr); err != nil || timedOut {
		return testrun.MapA{TimedOut: timedOut, Problem: "todd could not build the coverage map (" + fmt.Sprint(err) + ")"}
	}
	return testrun.MapA{Map: cov, Ran: cov.Units}
}

// passesStored is inner with the passes of each run stored: a pass is the
// tree's too (Q98); a failure may be a panic, which a units run tells.
type passesStored struct {
	inner cached.Runs
	vcs   vcs.VCS
	c     Config
}

func (p passesStored) Units(root string, files map[string]string, only []lang.Unit) testrun.MapA {
	a := p.inner.Units(root, files, only)
	passed := map[lang.UnitID]bool{}
	for _, u := range a.Ran { // none if a has a problem
		if !u.Failed {
			passed[lang.UnitID{u.Package, u.Test}] = true
		}
	}
	putResults(p.vcs, p.c, files, passed, "")
	return a
}

// CoverageRunIn is CoverageMap in shadow, a copy of root with files set that
// no test ran in yet and that the caller removes. It also runs units, every
// unit if all, in the same run as the map's stale units, each once (Q91,
// #548). ran are the units this run gave results for: their pass or fail is
// the tree's. A run killed at the test timeout is timedOut with a problem.
// now is the tree it scanned in shadow: ran's results are of that tree
// (#1767). The "coverage map" line's ms is this call's time, without the
// making of the copy.
func CoverageRunIn(vcs vcs.VCS, l lang.Language, c Config, root, shadow string, files map[string]string, units []lang.Unit, all bool) (m lang.CoverageMap, now covcache.Tree, ran []lang.Unit, timedOut bool, problem string) {
	start := time.Now()
	now, err := covcache.Scan(vcs, shadow, l)
	if err != nil {
		return lang.CoverageMap{}, now, nil, false, "todd could not read the shadow copy (" + err.Error() + ")"
	}
	now.Environment = MapEnvironment(l, c, root) // another environment's map is stale (#967, #1786)
	only := append([]lang.Unit(nil), units...)   // never the caller's array
	// The stale entries by cause, for the coverage map line (#1015).
	var causes []any
	var cached covcache.Cache // not read if all
	if !all {
		standing, conversions := Standing(vcs, l, c, root, files), Conversions(vcs, l, c, root, files) // an unseen file through standing lines (#920)
		var stale cachedpkg.Staleness
		cached, stale = refreshBase(c, root, now, func(from covcache.Cache) (s cachedpkg.Staleness) {
			s.Units, s.By, s.Every = covcache.StaleWith(from, now, shadow, standing, conversions)
			return s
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
		m := covcache.Moved(cached.Map, cached.Tree, now)
		_ = covcache.Save(root, covcache.Cache{Tree: now, Map: m}) // the map of now: of HEAD if clean (#194)
		return m, now, nil, false, ""
	}
	// Each map run logs one "coverage map" line (#532): in full or only the
	// stale units, how many ran and how many the map holds, from todd's own
	// values, and the stale entries by cause; a hit above runs nothing and
	// logs none.
	kind := "stale"
	if all {
		only, kind = nil, "full"
	}
	werr, timedOut, err, cov, perr := CoverageUnits(l, c, only, shadow)
	if err := errors.Join(werr, err, perr); err != nil || timedOut {
		problem = "todd could not build the coverage map (" + fmt.Sprint(err) + ")"
		c.LogLine("coverage map", append([]any{"ms", time.Since(start).Milliseconds(), "cached", kind, "units", 0, "total", 0, "timed_out", timedOut, "problem", problem}, causes...)...)
		return lang.CoverageMap{}, now, nil, timedOut, problem
	}
	ran = cov.Units
	passed := map[lang.UnitID]bool{}
	for _, u := range ran {
		if !u.Failed {
			passed[lang.UnitID{u.Package, u.Test}] = true
		}
	}
	putResults(vcs, c, files, passed, "") // a pass is the tree's too (Q98); a failure may be a panic, which a units run tells
	if only != nil {
		var whole []string // packages re-run whole
		for _, u := range only {
			if u.Test == "" {
				whole = append(whole, u.Package)
			}
		}
		cov = covcache.Merge(covcache.Moved(covcache.Forget(cached.Map, only), cached.Tree, now), cov, whole...) // a data set gone leaves the map (#227)
	}
	_ = mapFiles{}.Save(root, covcache.Cache{Tree: now, Map: cov}) // no cache: the next map is built in full
	c.LogLine("coverage map", append([]any{"ms", time.Since(start).Milliseconds(), "cached", kind, "units", len(ran), "total", len(cov.Units), "timed_out", false}, causes...)...)
	return cov, now, ran, false, ""
}
