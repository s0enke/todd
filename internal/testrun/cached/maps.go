// Package cached is the test run port's caching adapter (#1597): it keeps the
// coverage maps it answered and runs only the units a kept map leaves stale,
// for a tree that todd has not run also those that failed in it (#2095).
package cached

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/savedby"
	"github.com/s0enke/todd/internal/staleness"
	"github.com/s0enke/todd/internal/testrun"
)

// Runs runs units of root with files set, every unit if only is nil and none
// if it is empty (lang.Language.Units), with coverage. Its answer's map holds
// the units it ran, no others.
type Runs interface {
	Units(root string, files map[string]string, only []lang.Unit) testrun.MapA
}

// Scanned is a tree as the staleness rules read it: its scan, the dir its
// lines are read from, and the language's answers about its lines, nil if it
// has none.
type Scanned struct {
	Now         covermap.Tree
	Dir         string
	Standing    func([]lang.Line) (map[lang.Line]lang.Stand, error)
	Conversions func([]lang.Line) ([]lang.Line, error)
	// Deps lists the packages that the tests of each package link (Q66),
	// called once and before a run: nil for a language without a package
	// graph, and false if the tree cannot be listed. Nil: no such list.
	Deps func() (listed map[string][]string, ok bool)
	// Edges are, for each package with tests, a hash of the imports between
	// the packages that its tests link (#2233), read after Deps and before a
	// run: false if they cannot be read. Nil: the language has no order of
	// initialization, and Order is nil too.
	Edges func() (edges map[string]string, ok bool)
	// Order is the order of initialization of the tests of pkg, nil if there
	// is none to read. It costs a build.
	Order func(pkg string) []string
}

// Maps answers for the coverage map of a tree from the map in Kept it is
// nearest to (#145): Inner runs only the units that map leaves stale, for a
// tree that todd has not run also those that failed in it (#2095). Scan
// reads the tree asked for, or says why it cannot, and Log takes the metrics
// lines. Take gives those of units that have a stored result for the tree
// asked for, with whether each passed and whose it is; nil: none has.
type Maps struct {
	Inner Runs
	Kept  Store
	Take  func(q testrun.MapQ, units []lang.Unit) (known map[lang.UnitID]bool, whose map[lang.UnitID]savedby.Clone)
	Scan  func(q testrun.MapQ) (Scanned, string)
	Log   func(msg string, args ...any)
	// Flight holds the check's questions being answered now: a second asker
	// of one waits and takes its answer, which is read only (#2067). Each
	// adapter of the check gets the same one. Nil: each asker is on its own.
	Flight *singleflight.Group
}

// taken are the units asked beside the map that need no run (#1476): each
// has a stored pass for the tree and an entry in kept that is not failed,
// and no other unit of the run, asked or stale, runs it anyway. whose has the
// clone of each of these passes (#2084).
func (m Maps) taken(q testrun.MapQ, kept lang.CoverageMap, stale []lang.Unit) (known map[lang.UnitID]bool, whose []savedby.Clone) {
	if m.Take == nil {
		return nil, nil
	}
	mapped := map[lang.UnitID]bool{}
	for _, u := range kept.Units {
		mapped[lang.UnitID{u.Package, u.Test}] = !u.Failed
	}
	var fresh []lang.Unit
	for _, u := range q.Also {
		covers := func(a lang.Unit) bool { return covermap.Covers(a, u) }
		wider := func(a lang.Unit) bool { return a.Test != u.Test && covers(a) }
		if mapped[lang.UnitID{u.Package, u.Test}] && !slices.ContainsFunc(stale, covers) && !slices.ContainsFunc(q.Also, wider) {
			fresh = append(fresh, u)
		}
	}
	known, by := m.Take(q, fresh)
	maps.DeleteFunc(known, func(_ lang.UnitID, passed bool) bool { return !passed })
	for id := range known {
		whose = append(whose, by[id])
	}
	return known, whose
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

func (m Maps) Map(q testrun.MapQ) testrun.MapA {
	start := time.Now()
	s, problem := m.Scan(q)
	if problem != "" {
		if q.Unseen { // the run may tell why, as a fact about the tree
			a := m.Inner.Units(q.Root, q.Files, []lang.Unit{})
			if a.Problem == "" {
				a.Problem = problem
			}
			m.Log("coverage map", "ms", time.Since(start).Milliseconds(), "cached", "unread", "units", 0, "total", 0, "timed_out", a.TimedOut, "problem", a.Problem)
			if a.Cause != "" {
				return a
			}
			if a.Problem != problem { // the run did not take place or was killed: the user needs both
				return testrun.MapA{Problem: problem + "; " + a.Problem, TimedOut: a.TimedOut}
			}
		}
		return testrun.MapA{Problem: problem}
	}
	if m.Flight == nil {
		return m.fromKept(q, s, start)
	}
	// The key is the whole question and the tree scanned for it, as the answer
	// is of that tree (#1767): %#v quotes strings and sorts map keys. A unit is
	// named by its package and test: a run reads no more of it (#2101).
	asked := q
	asked.Also = nil
	for _, u := range q.Also {
		asked.Also = append(asked.Also, lang.Unit{Package: u.Package, Test: u.Test})
	}
	key := fmt.Sprintf("%#v", []any{asked, s.Now.Files, s.Now.Environment})
	a, _, _ := m.Flight.Do(key, func() (any, error) { return m.fromKept(q, s, start), nil })
	return a.(testrun.MapA)
}

// fromKept answers q, of the tree s, from the nearest kept map: it picks the
// stale units, runs and merges them, and keeps the map. start is when q was
// asked.
func (m Maps) fromKept(q testrun.MapQ, s Scanned, start time.Time) testrun.MapA {
	only := append([]lang.Unit(nil), q.Also...) // never the caller's array
	all := q.All
	// The stale entries by cause, for the coverage map line (#1015).
	var causes []any
	var kept covermap.Taken // not read if all
	var taken map[lang.UnitID]bool
	var whose []savedby.Clone     // of the taken passes
	var links map[string][]string // what the packages of the tree link (Q66)
	listed := true
	if s.Deps != nil {
		links, listed = s.Deps()
	}
	now := covermap.Taken{Tree: s.Now, Deps: links} // the map to keep
	if s.Edges != nil && listed {
		now.Edges, listed = s.Edges()
	}
	asked := &orders{ask: s.Order}
	if !all {
		var stale leftStale
		kept, stale = refreshBase(m.Kept, m.Log, q.Root, s.Now, func(from covermap.Taken) (left leftStale) {
			if !listed {
				return leftStale{every: true}
			}
			// a deleted test tells nothing about who reads a file (#1528)
			from.Map = covermap.Forget(from.Map, staleness.Gone(from, s.Now))
			if now.Edges != nil && from.Tree.Environment == s.Now.Environment { // of another one every unit is stale: no build for its orders
				left.order = staleness.Reordered(from, links, now.Edges, asked.of)
			}
			left.units, left.by, left.every = staleness.StaleLinked(from, s.Now, s.Dir, s.Standing, s.Conversions, links, left.order.Stale...) // an unseen file through standing lines (#920)
			return left
		})
		all = stale.every
		now.Orders = stale.order.Orders
		if !all {
			logUnknown(m.Log, stale.order.Unknown)
			taken, whose = m.taken(q, kept.Map, stale.units)
		}
		if len(taken) > 0 {
			only = slices.DeleteFunc(only, func(u lang.Unit) bool { return taken[lang.UnitID{u.Package, u.Test}] })
			m.Log("store hit", append([]any{"store", "tests", "hits", len(taken), "runs", len(only)}, savedby.Counted(whose...)...)...) // the hit rate, as the plain run's (#698)
		}
		only = append(only, stale.units...)
		failed := 0
		if q.Unseen && !all {
			for _, u := range covermap.Forget(kept.Map, staleness.Gone(kept, s.Now)).Units {
				if u.Failed { // in another tree: this one's result is not known (#2095)
					u.Test = lang.TopTest(u.Test) // it may now fail before it comes to the data set
					only = append(only, u)
					failed++
				}
			}
		}
		for _, k := range []string{"by_func", "by_dir", "by_test", "by_read", "by_unseen", "by_decl", "by_conv", "by_link", "whole_pkgs"} {
			if stale.by[k] > 0 {
				causes = append(causes, k, stale.by[k])
			}
		}
		if failed > 0 {
			causes = append(causes, "by_failed", failed)
		}
		causes = append(causes, asked.cost()...)
	}
	if len(only) == 0 {
		only = []lang.Unit{} // none: nil is every unit
	}
	if !all && len(only) == 0 && !q.Unseen {
		now.Map = staleness.Moved(kept.Map, kept.Tree, s.Now)
		_ = m.Kept.Save(q.Root, now) // the map of now: of HEAD if clean (#194)
		if asked.builds > 0 {
			m.Log("coverage map", append([]any{"ms", time.Since(start).Milliseconds(), "cached", "kept", "units", 0, "total", len(now.Map.Units), "timed_out", false}, causes...)...)
		}
		return testrun.MapA{Map: now.Map, Ran: withTaken(nil, now.Map, taken)}
	}
	// Each map run logs one "coverage map" line (#532): in full or only the
	// stale units, how many ran and how many the map holds, from todd's own
	// values, and the stale entries by cause; a hit above runs nothing and
	// logs none, unless it built a test binary for its order (#2233).
	kind := "stale"
	if all {
		only, kind = nil, "full"
	}
	a := m.Inner.Units(q.Root, q.Files, only)
	if a.Problem != "" {
		m.Log("coverage map", append([]any{"ms", time.Since(start).Milliseconds(), "cached", kind, "units", 0, "total", 0, "timed_out", a.TimedOut, "problem", a.Problem}, causes...)...)
		return testrun.MapA{TimedOut: a.TimedOut, Problem: a.Problem, Cause: a.Cause}
	}
	times := split(a.Map.Times) // the run's: the merged map has none
	if only != nil {
		var whole []string // packages re-run whole
		for _, u := range only {
			if u.Test == "" {
				whole = append(whole, u.Package)
			}
		}
		a.Map = covermap.Merge(staleness.Moved(covermap.Forget(kept.Map, only), kept.Tree, s.Now), a.Map, whole...) // a data set gone leaves the map (#227)
	}
	now.Map = a.Map
	_ = m.Kept.Save(q.Root, now) // no cache: the next map is built in full
	m.Log("coverage map", slices.Concat([]any{"ms", time.Since(start).Milliseconds(), "cached", kind, "units", len(a.Ran), "total", len(a.Map.Units), "timed_out", false}, causes, times)...)
	a.Ran = withTaken(a.Ran, a.Map, taken)
	return a
}

// split is where a map run's time went (#1511), for the coverage map line:
// the ms of each phase, and of each package's build and list. Nothing if the
// adapter does not measure it.
func split(t *lang.MapTimes) []any {
	if t == nil {
		return nil
	}
	type pkg struct {
		Package string `json:"package"`
		BuildMs int64  `json:"build_ms"`
		ListMs  int64  `json:"list_ms"`
	}
	var pkgs []pkg
	for _, p := range t.Packages {
		pkgs = append(pkgs, pkg{p.Package, p.Build.Milliseconds(), p.List.Milliseconds()})
	}
	return []any{"build_ms", t.Build.Milliseconds(), "tests_ms", t.Tests.Milliseconds(), "sets_ms", t.Sets.Milliseconds(), "package_times", pkgs}
}
