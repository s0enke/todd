package runwire

import (
	"errors"
	"os"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/savedby"
	"github.com/s0enke/todd/internal/staleness"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/cached"
	"github.com/s0enke/todd/internal/testrun/plain"
	"github.com/s0enke/todd/internal/vcs"
)

// Kept is the file store of the kept maps as a package variable (#1726). The
// core gets its store as a parameter from the Configurator (#1727). Only
// check.checkEdit and tests still read the variable, until #1598.
var Kept testrun.KeptMaps = cached.Files{}

// Maps is the test run port's coverage map as todd wires it (#1597): the
// caching adapter over the one that stores each run's passes over the plain
// run, each question in its own shadow copy.
func Maps(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config) testrun.Maps {
	return wiredMaps{kept, vcs, l, c}
}

type wiredMaps struct {
	kept testrun.KeptMaps
	vcs  vcs.VCS
	l    lang.Language
	c    runner.Config
}

func (w wiredMaps) Map(q testrun.MapQ) testrun.MapA {
	a, _ := MapOf(w.kept, w.vcs, w.l, w.c, q)
	return a
}

// MapOf is the answer of Maps(kept, vcs, l, c) to q, with the tree that its run
// read: a start saves the map of its own run (#1700).
func MapOf(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, q testrun.MapQ) (testrun.MapA, covermap.Tree) {
	shadow, problem := runner.ShadowWith(vcs, q.Root, q.Files, runner.VendorOf(l)...)
	if problem != "" {
		return testrun.MapA{Problem: problem}, covermap.Tree{}
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	return mapIn(kept, vcs, l, c, shadow, q)
}

// mapIn answers q in shadow, a copy of q's tree that no test ran in yet and
// that the caller removes. now is the tree it scanned there.
func mapIn(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, shadow string, q testrun.MapQ) (a testrun.MapA, now covermap.Tree) {
	now, unread := staleness.Scan(vcs, shadow, l)
	now.Environment = runner.MapEnvironment(l, c, q.Root) // another environment's map is stale (#967, #1786)
	// Asked before the map: a problem of its Scan can end as an amber cause
	// (#2065), and no bindings are no fact about the tests (#2231).
	bindings, err := runner.BindingsOf(kept, vcs, l, c, q.Root, shadow, now)
	if err != nil {
		return testrun.MapA{Problem: "todd could not read the bindings of the code (" + err.Error() + ")", Unbound: true}, covermap.Tree{}
	}
	now.Bindings = bindings
	check := runner.CacheOf(vcs, c)
	check.Log = func(string, ...any) {}  // cached.Maps logs the hits
	check.Events = domainevent.Discard{} // cached.Maps emits the hits
	run := plain.Maps{L: l, C: c, Dir: shadow}
	var inner cached.Runs = run
	if b, ok := l.(lang.UnseenBuilder); ok && q.Unseen {
		inner = plain.UnseenMaps{Maps: run, B: b}
	}
	built := func() {} // removes the copy that the orders were built in
	defer func() { built() }()
	a = cached.Maps{
		Inner: cached.PassesStored{Inner: inner, Check: check},
		Kept:  kept,
		Take: func(q testrun.MapQ, units []lang.Unit) (map[lang.UnitID]bool, map[lang.UnitID]savedby.Clone) {
			known, whose, _ := check.TakeFrom(testrun.UnitsQ{Root: q.Root, Files: q.Files, Units: units})
			return known, whose
		},
		Scan: func(q testrun.MapQ) (cached.Scanned, string) {
			if unread != nil {
				return cached.Scanned{}, "todd could not read the shadow copy (" + unread.Error() + ")"
			}
			s := cached.Scanned{
				Now: now, Dir: shadow, Standing: runner.Standing(vcs, l, c, q.Root, q.Files), Conversions: runner.Conversions(vcs, l, c, q.Root, q.Files),
				Deps: func() (map[string][]string, bool) { return linked(l, c, shadow) },
			}
			e, edges := l.(lang.ImportEdger)
			o, orders := l.(lang.InitOrderer)
			if edges && orders {
				if c.Listings == nil {
					c.Listings = &runner.Listings{} // Deps and Edges read one listing
				}
				s.Edges = func() (map[string]string, bool) { return importEdges(l, e, c, shadow) }
				s.Order, built = initOrders(vcs, l, o, c, q)
			}
			return s, ""
		},
		Log:    c.LogLine,
		Events: c,
		Flight: c.FlightGroup(),
	}.Map(q)
	return a, now
}

// importEdges is e's hash of the imports for each package with tests of the
// tree in dir (#2233), not ok if the tree cannot be listed.
func importEdges(l lang.Language, e lang.ImportEdger, c runner.Config, dir string) (edges map[string]string, ok bool) {
	stdout, exit, timedOut, err := c.List(dir, l.DepsCommand())
	edges, perr := e.ParseImportEdges(stdout)
	if err != nil || exit != 0 || timedOut || perr != nil {
		return nil, false
	}
	return edges, true
}

// initOrders gives order, o's order of initialization of the tests of a package
// in q's tree (#2233), nil if there is none to read. All orders are built in
// one copy, made for the first of them: the tests run in another one, without
// the files of the command. done removes the copy.
func initOrders(vcs vcs.VCS, l lang.Language, o lang.InitOrderer, c runner.Config, q testrun.MapQ) (order func(pkg string) []string, done func()) {
	shadow := ""
	order = func(pkg string) []string {
		if shadow == "" {
			shadow, _ = runner.ShadowWith(vcs, q.Root, q.Files, runner.VendorOf(l)...)
		}
		if shadow == "" {
			return nil
		}
		a := o.InitOrderCommand(pkg)
		if runner.WriteFiles(shadow, a.Files) != nil {
			return nil
		}
		stdout, exit, timedOut, err := c.Run(shadow, c.TestTimeout, a.Argv)
		read, perr := o.ParseInitOrder(stdout)
		if err != nil || exit != 0 || timedOut || perr != nil {
			return nil
		}
		return read
	}
	return order, func() { _ = os.RemoveAll(shadow) }
}

// linked are the packages that the tests of each package of the tree in dir
// link (Q66). They are nil, and ok, for a language without a package graph;
// not ok if the tree cannot be listed.
func linked(l lang.Language, c runner.Config, dir string) (links map[string][]string, ok bool) {
	stdout, exit, timedOut, err := c.List(dir, l.DepsCommand())
	links, perr := l.ParseDeps(stdout)
	if errors.Is(perr, lang.ErrNoPackageGraph) {
		return nil, true
	}
	if err != nil || exit != 0 || timedOut || perr != nil {
		return nil, false
	}
	return links, true
}

// CoverageRunIn is Maps' answer in shadow, a copy of root with files set that
// no test ran in yet and that the caller removes. It also runs units, every
// unit if all, in the same run as the map's stale units, each once (Q91,
// #548), but a unit with a stored pass for the tree and a fresh map entry
// (#1476). ran are the units this run gave results for and those taken from
// the store: their pass or fail is the tree's. A run killed at the test timeout is timedOut with a problem.
// now is the tree it scanned in shadow: ran's results are of that tree
// (#1767). The "coverage map" line's ms is this call's time, without the
// making of the copy, its scan and the load of its bindings (#2234).
func CoverageRunIn(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, shadow string, files map[string]string, units []lang.Unit, all bool) (m lang.CoverageMap, now covermap.Tree, ran []lang.Unit, timedOut bool, problem string) {
	a, now := mapIn(kept, vcs, l, c, shadow, testrun.MapQ{Root: root, Files: files, Also: units, All: all})
	return a.Map, now, a.Ran, a.TimedOut, a.Problem
}
