package mutation

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testedit"
)

// SelectionFacts are what a caller holds for choosing a mutation run's
// tests (#1330): the coverage map, and the edited file with its content
// (the map's lines of file are content's, #620).
type SelectionFacts struct {
	Map           lang.CoverageMap
	File, Content string
	Passing       []lang.UnitID // nil: every unit may run; else only these (#1028)
}

// Selection chooses the tests of a mutation run from its facts (#1330).
type Selection struct {
	l    lang.Language
	c    runner.Config
	root string
	f    SelectionFacts
}

// Choice is a selection's answer for a package's functions: the tests to
// run and their limit, or the whole package and why. With Whole set, nil
// Tests is every test of the package; with Passing given, Tests is never
// nil there: the package's passing units, and empty runs no test (#1028).
type Choice struct {
	Tests []string
	Limit time.Duration
	Whole string
}

// NewSelection is the selection of l's mutation runs in root by f.
func NewSelection(l lang.Language, c runner.Config, root string, f SelectionFacts) Selection {
	return Selection{l, c, root, f}
}

// For is the choice for funcs of package dir pkg: of the tests a mutation
// run of pkg can run (and that pass, if Passing is given), those that ran
// one of funcs or a line outside every function, those the edit changes or
// adds, and the passing units the map does not know (#1319). If no unit ran
// funcs, it is the whole package: with Passing given, its passing units.
func (s Selection) For(pkg string, funcs []string) Choice {
	runs := runsIn(s.f.Map, pkg, s.l)
	of, edited := testedit.EditedTests(s.f.Map, s.f.File, s.root, s.l, s.f.Content)
	passes := func(u lang.Unit) bool {
		return s.f.Passing == nil || slices.Contains(s.f.Passing, lang.UnitID{u.Package, lang.TopTest(u.Test)})
	}
	tests := map[string]bool{}
	if runs(of) {
		for _, name := range edited {
			if passes(lang.Unit{Package: of, Test: name}) {
				tests[name] = true
			}
		}
	}
	ran := false
	for _, u := range s.f.Map.Units {
		if !runs(u.Package) || !passes(u) {
			continue
		}
		for f, lines := range covcache.RanBy([]lang.Unit{u}, u.Package, nil) {
			if filepath.Dir(f) != pkg || s.l.Classify(f) != lang.Production {
				continue
			}
			src, _ := os.ReadFile(filepath.Join(s.root, f)) // unreadable: it names no function, so the unit is chosen
			// The map is of root's tree with file's edit (#620): file's lines are content's, not the disk's.
			if f == filepath.Clean(s.f.File) {
				src = []byte(s.f.Content)
			}
			names, _ := s.l.ChangedFuncs(src, lines)
			if names == nil || slices.ContainsFunc(names, func(n string) bool { return slices.Contains(funcs, n) }) { // nil: lines outside every function, which funcs may read
				tests[lang.TopTest(u.Test)], ran = true, true
			}
		}
	}
	// A passing unit the map does not know may run funcs (#1319); one of a
	// package the map does not know runs by name in every dir (#1207).
	known := map[lang.UnitID]bool{}
	for _, u := range s.f.Map.Units {
		known[lang.UnitID{u.Package, lang.TopTest(u.Test)}] = true
	}
	for _, id := range s.f.Passing {
		if _, mapped := s.f.Map.Packages[id[0]]; !known[id] && (!mapped || runs(id[0])) {
			tests[id[1]] = true
		}
	}
	if !ran { // with the passing units given, the whole package is only its passing ones: a failing test detects every mutant
		var whole []string
		if s.f.Passing != nil {
			whole = []string{} // none passes: no test, not every test
		}
		for _, id := range s.f.Passing {
			if _, mapped := s.f.Map.Packages[id[0]]; !mapped || runs(id[0]) {
				whole = append(whole, id[1])
			}
		}
		var passing []lang.Unit
		for _, u := range s.f.Map.Units {
			if runs(u.Package) && passes(u) {
				passing = append(passing, u)
			}
		}
		// Never shorter than the run of only them (#1287) or of the whole package.
		c := Choice{Tests: whole, Limit: max(runner.UnitsLimit(s.c, passing).UnitTimeout, s.c.TestTimeout), Whole: "no unit ran funcs"}
		s.c.LogLine("selection", "package", pkg, "whole", c.Whole) // no fallback to the whole package is silent
		return c
	}
	// The mutant's limit is the chosen tests' (#1066): a slow test that
	// does not run funcs never runs the mutant.
	var chosen, units []lang.Unit
	timed := map[string]bool{}
	for _, u := range s.f.Map.Units {
		if runs(u.Package) {
			units = append(units, u)
			timed[lang.TopTest(u.Test)] = true
		}
		if runs(u.Package) && tests[lang.TopTest(u.Test)] {
			chosen = append(chosen, u)
		}
	}
	limit := runner.UnitsLimit(s.c, chosen).UnitTimeout // 0: a chosen unit has no time
	for name := range tests {
		if !timed[name] { // one the edit adds
			limit = 0
		}
	}
	if limit == 0 { // never shorter than the package's limit or the timeout: a cut-short mutant counts as detected
		limit = max(runner.UnitsLimit(s.c, units).UnitTimeout, s.c.TestTimeout)
	}
	return Choice{Tests: slices.Sorted(maps.Keys(tests)), Limit: limit}
}

// Mutator is s's language for Set's mutation runs (#1330): each package's
// run is For's choice, carrying the map for pass one's per-mutant plan
// (#1094).
func (s Selection) Mutator() lang.Language {
	return Selecting(s.l, func(pkg string, funcs []string) lang.Language {
		c := s.For(pkg, funcs)
		if c.Tests == nil { // the whole package, every test: For logged why
			return s.l
		}
		return running{Language: s.l, t: s.l.(lang.TestsMutator), tests: c.Tests, limit: c.Limit, cov: s.f.Map}
	})
}
