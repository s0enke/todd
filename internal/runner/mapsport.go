package runner

import (
	"errors"
	"fmt"
	"os"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/cached"
	"github.com/s0enke/todd/internal/vcs"
)

// Kept is the file store of the kept maps as a package variable (#1726). The
// core gets its store as a parameter from the Configurator (#1727). Only
// check.checkEdit and tests still read the variable, until #1598.
var Kept testrun.KeptMaps = cached.Files{}

// Maps is the test run port's coverage map as todd wires it (#1597): the
// caching adapter over the one that stores each run's passes over the plain
// run, each question in its own shadow copy.
func Maps(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c Config) testrun.Maps {
	return wiredMaps{kept, vcs, l, c}
}

type wiredMaps struct {
	kept testrun.KeptMaps
	vcs  vcs.VCS
	l    lang.Language
	c    Config
}

func (w wiredMaps) Map(q testrun.MapQ) testrun.MapA {
	a, _ := MapOf(w.kept, w.vcs, w.l, w.c, q)
	return a
}

// MapOf is the answer of Maps(kept, vcs, l, c) to q, with the tree that its run
// read: a start saves the map of its own run (#1700).
func MapOf(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c Config, q testrun.MapQ) (testrun.MapA, covermap.Tree) {
	shadow, problem := ShadowWith(vcs, q.Root, q.Files, VendorOf(l)...)
	if problem != "" {
		return testrun.MapA{Problem: problem}, covermap.Tree{}
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	return MapIn(kept, vcs, l, c, shadow, q)
}

// MapIn answers q in shadow, a copy of q's tree that no test ran in yet and
// that the caller removes. now is the tree it scanned there.
func MapIn(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c Config, shadow string, q testrun.MapQ) (a testrun.MapA, now covermap.Tree) {
	now, unread := staleness.Scan(vcs, shadow, l)
	now.Environment = MapEnvironment(l, c, q.Root) // another environment's map is stale (#967, #1786)
	// Asked before the map: a problem of its Scan can end as an amber cause
	// (#2065), and no bindings are no fact about the tests (#2231).
	bindings, err := BindingsOf(kept, vcs, l, c, q.Root, shadow, now)
	if err != nil {
		return testrun.MapA{Problem: "todd could not read the bindings of the code (" + err.Error() + ")", Unbound: true}, covermap.Tree{}
	}
	now.Bindings = bindings
	check := CacheOf(vcs, c)
	check.Log = func(string, ...any) {} // cached.Maps logs the hits
	plain := PlainMaps{L: l, C: c, Dir: shadow}
	var inner cached.Runs = plain
	if b, ok := l.(lang.UnseenBuilder); ok && q.Unseen {
		inner = UnseenMaps{PlainMaps: plain, B: b}
	}
	built := func() {} // removes the copy that the orders were built in
	defer func() { built() }()
	a = cached.Maps{
		Inner: PassesStored{Inner: inner, VCS: vcs, C: c},
		Kept:  kept,
		Stored: func(q testrun.MapQ, units []lang.Unit) map[lang.UnitID]bool {
			known, _ := check.Take(testrun.UnitsQ{Root: q.Root, Files: q.Files, Units: units})
			return known
		},
		Scan: func(q testrun.MapQ) (cached.Scanned, string) {
			if unread != nil {
				return cached.Scanned{}, "todd could not read the shadow copy (" + unread.Error() + ")"
			}
			s := cached.Scanned{
				Now: now, Dir: shadow, Standing: Standing(vcs, l, c, q.Root, q.Files), Conversions: Conversions(vcs, l, c, q.Root, q.Files),
				Deps: func() (map[string][]string, bool) { return Linked(l, c, shadow) },
			}
			e, edges := l.(lang.ImportEdger)
			o, orders := l.(lang.InitOrderer)
			if edges && orders {
				if c.Listings == nil {
					c.Listings = &Listings{} // Deps and Edges read one listing
				}
				s.Edges = func() (map[string]string, bool) { return ImportEdges(l, e, c, shadow) }
				s.Order, built = InitOrders(vcs, l, o, c, q)
			}
			return s, ""
		},
		Log:    c.LogLine,
		Flight: c.FlightGroup(),
	}.Map(q)
	return a, now
}

// ImportEdges is e's hash of the imports for each package with tests of the
// tree in dir (#2233), not ok if the tree cannot be listed.
func ImportEdges(l lang.Language, e lang.ImportEdger, c Config, dir string) (edges map[string]string, ok bool) {
	stdout, exit, timedOut, err := c.List(dir, l.DepsCommand())
	edges, perr := e.ParseImportEdges(stdout)
	if err != nil || exit != 0 || timedOut || perr != nil {
		return nil, false
	}
	return edges, true
}

// InitOrders gives order, o's order of initialization of the tests of a package
// in q's tree (#2233), nil if there is none to read. All orders are built in
// one copy, made for the first of them: the tests run in another one, without
// the files of the command. done removes the copy.
func InitOrders(vcs vcs.VCS, l lang.Language, o lang.InitOrderer, c Config, q testrun.MapQ) (order func(pkg string) []string, done func()) {
	shadow := ""
	order = func(pkg string) []string {
		if shadow == "" {
			shadow, _ = ShadowWith(vcs, q.Root, q.Files, VendorOf(l)...)
		}
		if shadow == "" {
			return nil
		}
		a := o.InitOrderCommand(pkg)
		if WriteFiles(shadow, a.Files) != nil {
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

// Linked are the packages that the tests of each package of the tree in dir
// link (Q66). They are nil, and ok, for a language without a package graph;
// not ok if the tree cannot be listed.
func Linked(l lang.Language, c Config, dir string) (links map[string][]string, ok bool) {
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

// PlainMaps is the coverage run with nothing kept: each unit asked for runs
// alone with coverage in dir, a shadow copy of the tree. dir already is the
// question's root with its files set (mapIn's caller makes it), so Units
// reads neither.
type PlainMaps struct {
	L   lang.Language
	C   Config
	Dir string
}

func (p PlainMaps) Units(_ string, _ map[string]string, only []lang.Unit) testrun.MapA {
	werr, timedOut, err, cov, perr := CoverageUnits(p.L, p.C, only, p.Dir)
	return answerOf(werr, err, perr, timedOut, only, cov)
}

// answerOf is the port's answer of a coverage run that was asked for only.
func answerOf(werr error, err error, perr error, timedOut bool, only []lang.Unit, cov lang.CoverageMap) testrun.MapA {
	if err := errors.Join(werr, err, perr); err != nil || timedOut {
		cause := ""
		switch {
		case errors.Is(err, ErrAtDeadline): // no fact about the tree
		case timedOut && only != nil && len(only) == 0: // nor this: no test ran (#2065)
		case timedOut:
			cause = "timeout"
		case errors.Is(perr, lang.ErrNoBuild):
			cause = "compile-error"
		}
		return testrun.MapA{TimedOut: timedOut, Problem: "todd could not build the coverage map (" + fmt.Sprint(err) + ")", Cause: cause}
	}
	return testrun.MapA{Map: cov, Ran: cov.Units}
}

// PassesStored is inner with the passes of each run stored: a pass is the
// tree's too (Q98); a failure may be a panic, which a units run tells.
type PassesStored struct {
	Inner cached.Runs
	VCS   vcs.VCS
	C     Config
}

func (p PassesStored) Units(root string, files map[string]string, only []lang.Unit) testrun.MapA {
	a := p.Inner.Units(root, files, only)
	passed := map[lang.UnitID]bool{}
	for _, u := range a.Ran { // none if a has a problem
		if !u.Failed {
			passed[lang.UnitID{u.Package, u.Test}] = true
		}
	}
	CacheOf(p.VCS, p.C).Put(testrun.UnitsQ{Root: root, Files: files}, testrun.UnitsA{Results: passed})
	return a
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
func CoverageRunIn(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c Config, root, shadow string, files map[string]string, units []lang.Unit, all bool) (m lang.CoverageMap, now covermap.Tree, ran []lang.Unit, timedOut bool, problem string) {
	a, now := MapIn(kept, vcs, l, c, shadow, testrun.MapQ{Root: root, Files: files, Also: units, All: all})
	return a.Map, now, a.Ran, a.TimedOut, a.Problem
}
