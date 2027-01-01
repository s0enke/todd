package mutation

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/testrun"
)

// SelectionFacts are what a caller holds for choosing a mutation run's
// tests (#1330), such as the edited file with its content. The map of the
// run's tree is none of them: BoundSelection asks for it itself (#2126, #2129).
type SelectionFacts struct {
	File, Content string
	Passing       []lang.UnitID // nil: every unit may run; else only these (#1028)
	// LeftOut are units that passed at the last green and that the run after
	// the edit left out (#1270). BoundSelection counts each as passing if the
	// run's tree still has it (#2128). Passing is given beside them, not nil.
	LeftOut []lang.UnitID
	// LastGreen is the last green's map, with its lines moved to the run's
	// tree. BoundSelection chooses by it if that tree has no map of its own, and
	// takes from it the place of a package that the own map lacks (#2128).
	LastGreen lang.CoverageMap
	// Reach is the package dirs each package dir's tests reach
	// (lang.TestDepDirser), from ListReachBy on the tree with the edit
	// (#1389); nil: unknown, as is one package's nil (#1913).
	Reach map[string]map[string]bool
	// Built are the files a build of the listed packages compiles, from
	// the same listing (ListReachBuiltBy). nil: unknown, so no file leaves
	// a key (leaves).
	Built map[string]bool
	// Calls say what the tests could call on the run's tree (#2069).
	Calls Calls
}

// Selection chooses the tests of a mutation run from its facts (#1330).
type Selection struct {
	l      lang.Language
	c      runner.Config
	root   string
	f      SelectionFacts
	cov    lang.CoverageMap  // the map of the run's tree, or f.LastGreen (BoundSelection)
	noMap  string            // why the map of the run's tree failed to load, if it did (#1326)
	files  map[string]string // the files whose lines in the map are not the disk's
	chosen *chosen
}

// chosen are a selection's choices by package and functions: each is
// chosen, and a whole package logged, once (#1362). Beside them is what each
// unit ran, by its package, its test and the package dir asked for (#2135). A
// caller asks for each function of a package in turn, and each time todd would
// parse every file that the unit ran.
type chosen struct {
	mu  sync.Mutex
	by  map[string]Choice
	ran map[[3]string]funcsRan
}

// funcsRan are the functions of a package's production files that a unit
// ran, or that it ran a line outside every function there.
type funcsRan struct {
	names   []string
	outside bool
}

// Choice is a selection's answer for a package's functions: the tests to
// run and their limit, or the whole package and why. With Whole set, nil
// Tests is every test of the package; with Passing given, Tests is never
// nil there: the package's passing units, and empty runs no test (#1028).
type Choice struct {
	Tests []string
	Limit time.Duration
	// CPULimit is the CPU time a mutant's run may burn, from the map CPU
	// times of the units Limit comes from (#1439); zero: none.
	CPULimit time.Duration
	Whole    string
}

// BoundSelection is the selection of l's mutation runs on root with files
// set over it, by m's map of that very tree (#2126). A caller cannot give
// that map (#2129). The edit of f names tests only if files hold it: in a
// run on the tree before the edit, a test that the edit adds has no result.
// The files count by their clean paths, as the map names files.
//
// A tree without a map, as one that does not build, is the one exception: the
// choice is by f.LastGreen (#2128). A choice of the whole package then says
// why there is no map; one that names tests does not. A package that the
// tree's map lacks has its place at the last green, so that its passing units
// are named only for the packages that may run them.
func BoundSelection(m testrun.Maps, l lang.Language, c runner.Config, root string, files map[string]string, f SelectionFacts) Selection {
	clean := map[string]string{}
	for file, content := range cycle.Undiffed(files) {
		clean[filepath.Clean(file)] = content
	}
	cov, problem := testrun.UnitsMap(m, root, clean)
	if problem != "" {
		cov = f.LastGreen
	}
	f.Passing = append(slices.Clip(f.Passing), standing(cov, f.LeftOut)...)
	packages := map[string]string{}
	maps.Copy(packages, f.LastGreen.Packages)
	maps.Copy(packages, cov.Packages) // the tree's own place counts
	cov.Packages = packages
	return Selection{l, c, root, f, cov, problem, clean, newChosen()}
}

// standing are the units of leftOut that the run's tree still has, by its
// map cov (#2128). A data set and its table are the same test: a table whose
// process ended early is one unit. A package that the map does not list keeps
// its units: a run that broke off gives a map without them.
func standing(cov lang.CoverageMap, leftOut []lang.UnitID) []lang.UnitID {
	has, tables := map[lang.UnitID]bool{}, map[lang.UnitID]bool{}
	for _, u := range cov.Units {
		has[lang.UnitID{u.Package, u.Test}] = true
		tables[lang.UnitID{u.Package, lang.TopTest(u.Test)}] = true
	}
	var out []lang.UnitID
	for _, id := range leftOut {
		_, listed := cov.Packages[id[0]]
		if !listed || has[id] || tables[id] || has[lang.UnitID{id[0], lang.TopTest(id[1])}] {
			out = append(out, id)
		}
	}
	return out
}

func newChosen() *chosen {
	return &chosen{by: map[string]Choice{}, ran: map[[3]string]funcsRan{}}
}

// PassesNone says whether no unit passes and none was left out: Passing is
// given and empty, so no run runs a test (#1028, #1362). With a unit left out
// it is false, also if the run's tree lacks that unit (#2128): its test is
// deleted, not broken, and the last green says whether a mutant is lost.
func (s Selection) PassesNone() bool {
	return s.f.Passing != nil && len(s.f.Passing) == 0 && len(s.f.LeftOut) == 0
}

// For is the choice for funcs of package dir pkg: of the tests a mutation
// run of pkg can run (and that pass, if Passing is given), those that ran
// one of funcs or a line outside every function, those the edit changes or
// adds, if the run's tree holds the edit (#2126), but none that it removes
// (#2127), and the passing units the map does not know (#1319). If no unit ran
// funcs, or funcs is nil (a run of every function), it is the whole
// package: with Passing given, its passing units. Each is chosen once.
func (s Selection) For(pkg string, funcs []string) Choice {
	key := pkg + "\x00" + strings.Join(funcs, "\x00")
	s.chosen.mu.Lock()
	defer s.chosen.mu.Unlock()
	c, ok := s.chosen.by[key]
	if !ok {
		c = s.choose(pkg, funcs)
		s.chosen.by[key] = c
	}
	return c
}

// choose is For's choice, made anew. EditedTests reads the lines of a changed
// helper from the file before the edit, but the map is of the tree after it
// (#2127). So it can name a test that does not reach the helper, or leave out
// one that does. No wrong verdict of this is known.
func (s Selection) choose(pkg string, funcs []string) Choice {
	runs := runsIn(s.cov, pkg, s.l)
	if funcs == nil {
		return s.whole(pkg, runs, "every function")
	}
	tests := map[string]bool{}
	if content, ok := s.files[filepath.Clean(s.f.File)]; ok && content == s.f.Content { // else the run's tree lacks the edit (#2126)
		of, edited := testedit.EditedTests(s.cov, s.f.File, s.root, s.l, s.f.Content)
		if runs(of) {
			gone := s.gone()
			for _, name := range edited {
				if !gone[name] && s.passes(lang.Unit{Package: of, Test: name}) {
					tests[name] = true
				}
			}
		}
	}
	ran := false
	for _, u := range s.cov.Units {
		if name, ok := s.passing(u); runs(u.Package) && ok && s.ranFuncs(u, pkg, funcs) {
			tests[name], ran = true, true
		}
	}
	for _, name := range s.unknownPassing(runs) {
		tests[name] = true
	}
	if !ran {
		return s.whole(pkg, runs, "no unit ran funcs")
	}
	limit, cpu := s.limit(tests, runs)
	return Choice{Tests: slices.Sorted(maps.Keys(tests)), Limit: limit, CPULimit: cpu}
}

// gone are the tests that the edited file had and its content lacks, by the
// language's parser: a run on the tree with the edit has no result of them
// (#2127).
func (s Selection) gone() map[string]bool {
	old, _ := os.ReadFile(filepath.Join(s.root, s.f.File)) // a new file: it had none
	had, _ := s.l.Tests(old)
	has, _ := s.l.Tests([]byte(s.f.Content))
	gone := map[string]bool{}
	for name := range had {
		if _, ok := has[name]; !ok {
			gone[name] = true
		}
	}
	return gone
}

// reachDirs are the dirs of the packages package dir pkg's tests link
// (#1389), from Reach; nil if unknown, and for the root package, which
// keeps the whole tree's key: its tests are where end-to-end tests start
// the project's programs, which they don't link. It is nil too if the
// tests run code they don't link, as a program they start: a unit of pkg
// ran a file outside the reach, or failed while mapped, so what it ran is
// unknown (#1913), if the edit changes or adds a test file in the reach
// (testsMapped), and if what pkg's tests read is unknown (#1391): a unit of pkg
// can't tell or may have read every file (#1528), it listed a dir or its
// record may be out of date (dataOnly), or the map has none. What a copy of
// an embedded file runs is in the reach (lang.TestDepDirser).
func (s Selection) reachDirs(pkg string) map[string]bool {
	dirs := s.f.Reach[pkg]
	if s.beyond(pkg, dirs) != "" || !s.testsMapped(dirs) {
		return nil
	}
	return dirs
}

// beyond says why the tests of package dir pkg may depend on more than the
// packages in dirs, which they link, by the rules of reachDirs but the one on
// the edit; "" if they do not.
func (s Selection) beyond(pkg string, dirs map[string]bool) string {
	if dirs == nil || pkg == "." {
		return "it is not known what the tests link"
	}
	runs := runsIn(s.cov, pkg, s.l)
	seen := false
	for _, u := range s.cov.Units {
		if !runs(u.Package) {
			continue
		}
		seen = true
		if u.Failed || u.Read == nil || u.Read.All || len(u.Read.Dirs) > 0 { // it may have run (#1913) or read (#1528) any file
			return "test " + u.Test + " may have run or read any file"
		}
		for _, b := range u.Ran {
			if !dirs[filepath.Dir(b.File)] {
				return "test " + u.Test + " ran file " + b.File + ", which is not linked"
			}
		}
	}
	switch {
	case !seen:
		return "the coverage map has no test of it"
	case !s.dataOnly(s.reads(pkg)):
		return "a test read code or a folder"
	}
	return ""
}

// reads are the names the units of package dir pkg opened or asked for
// (#1528). Each of its units can tell.
func (s Selection) reads(pkg string) map[string]bool {
	runs := runsIn(s.cov, pkg, s.l)
	out := map[string]bool{}
	for _, u := range s.cov.Units {
		if runs(u.Package) {
			for _, name := range slices.Concat(u.Read.Files, u.Read.Stats) {
				out[name] = true
			}
		}
	}
	return out
}

// dataOnly says whether each of names, but the root, is data. Only a changed
// data file re-runs its readers (#1528): a test that read code as text, or
// asked for a dir, whose code files come and go, may read other files now
// than its record says (#1391).
func (s Selection) dataOnly(names map[string]bool) bool {
	for name := range names {
		if name != "." && !s.data(name) {
			return false
		}
	}
	return true
}

// data says whether name is a data file or a missing manifest. Any other
// name that is gone may have been a dir (#1391).
func (s Selection) data(name string) bool {
	info, err := os.Stat(filepath.Join(s.root, name))
	if filepath.Base(name) == s.l.Manifest() && errors.Is(err, fs.ErrNotExist) {
		return true
	}
	return err == nil && !info.IsDir() && s.l.Classify(name) == lang.Other
}

// passes says whether u's test may run: every one, or only those of
// Passing (#1028).
func (s Selection) passes(u lang.Unit) bool {
	_, ok := s.passing(u)
	return ok
}

// plannedMap is the map pass one plans its mutants by (#1094): only the
// units that may run, so no mutant runs against a test that fails after
// the edit, which detects every mutant (#1622), each named by the name it
// runs by (roborev 2980). The units of one name are one unit (roborev
// 2983): the name runs them all, so their lines are its lines and their
// times sum, untimed if one is.
func (s Selection) plannedMap() lang.CoverageMap {
	m := s.cov
	m.Units = m.Units[:0:0] // nil stays nil: a run without a map
	at := map[lang.UnitID]int{}
	for _, u := range s.cov.Units {
		name, ok := s.passing(u)
		if !ok {
			continue
		}
		i, seen := at[lang.UnitID{u.Package, name}]
		if !seen {
			at[lang.UnitID{u.Package, name}] = len(m.Units)
			u.Test = name
			m.Units = append(m.Units, u)
			continue
		}
		w := &m.Units[i]
		w.Ran, w.Failed = slices.Concat(w.Ran, u.Ran), w.Failed || u.Failed
		w.Elapsed, w.CPU = summed(w.Elapsed, u.Elapsed), summed(w.CPU, u.CPU)
	}
	// A top-level test's name runs its data sets of their own names too (roborev 2986).
	for _, v := range m.Units {
		top := lang.TopTest(v.Test)
		if i, ok := at[lang.UnitID{v.Package, top}]; ok && top != v.Test {
			w := &m.Units[i]
			w.Elapsed, w.CPU = summed(w.Elapsed, v.Elapsed), summed(w.CPU, v.CPU)
		}
	}
	return m
}

// summed is a and b's sum, zero if one is zero or less: not measured.
func summed(a, b time.Duration) time.Duration {
	if a <= 0 || b <= 0 {
		return 0
	}
	return a + b
}

// passing is the name u runs by and whether it may run: its top-level
// test's, or with Passing given, its own if Passing names it, as a data
// set (roborev 877), else its top-level test's if Passing names that.
func (s Selection) passing(u lang.Unit) (string, bool) {
	if slices.Contains(s.f.Passing, lang.UnitID{u.Package, u.Test}) {
		return u.Test, true
	}
	return lang.TopTest(u.Test), s.f.Passing == nil || slices.Contains(s.f.Passing, lang.UnitID{u.Package, lang.TopTest(u.Test)})
}

// ranFuncs says whether the map's unit u ran one of funcs in pkg's
// production files, or a line outside every function there, which funcs
// may read.
func (s Selection) ranFuncs(u lang.Unit, pkg string, funcs []string) bool {
	key := [3]string{u.Package, u.Test, pkg}
	ran, ok := s.chosen.ran[key]
	if !ok {
		ran = s.funcsRan(u, pkg)
		s.chosen.ran[key] = ran
	}
	return ran.outside || slices.ContainsFunc(ran.names, func(n string) bool { return slices.Contains(funcs, n) })
}

// funcsRan is what unit u ran of pkg's production files, read anew.
func (s Selection) funcsRan(u lang.Unit, pkg string) (ran funcsRan) {
	for f, lines := range covermap.RanBy([]lang.Unit{u}, u.Package, nil) {
		if filepath.Dir(f) != pkg || s.l.Classify(f) != lang.Production {
			continue
		}
		src, _ := os.ReadFile(filepath.Join(s.root, f)) // unreadable: it names no function, so the unit is chosen
		// The map is of root's tree with files set (#620): their lines are not the disk's.
		if content, ok := s.files[f]; ok {
			src = []byte(content)
		}
		names, _ := s.l.ChangedFuncs(src, lines)
		if names == nil { // lines outside every function
			return funcsRan{outside: true}
		}
		ran.names = append(ran.names, names...)
	}
	return ran
}

// unknownPassing are the passing units the map does not know, which may
// run funcs (#1319): those of a package the run can run, and those of a
// package the map does not know, which run by name in every dir (#1207).
func (s Selection) unknownPassing(runs func(string) bool) []string {
	known := map[lang.UnitID]bool{}
	for _, u := range s.cov.Units {
		known[lang.UnitID{u.Package, lang.TopTest(u.Test)}], known[lang.UnitID{u.Package, u.Test}] = true, true
	}
	var names []string
	for _, id := range s.f.Passing {
		if _, mapped := s.cov.Packages[id[0]]; !known[id] && (!mapped || runs(id[0])) {
			names = append(names, id[1])
		}
	}
	return names
}

// whole is the choice of the whole package, for why, logged as a selection
// line: no fallback to the whole package is silent. With the passing units
// given, it is only the package's passing ones: a failing test detects
// every mutant.
func (s Selection) whole(pkg string, runs func(string) bool, why string) Choice {
	var tests []string
	if s.f.Passing != nil {
		tests = []string{} // none passes: no test, not every test
	}
	for _, id := range s.f.Passing {
		if _, mapped := s.cov.Packages[id[0]]; !mapped || runs(id[0]) {
			tests = append(tests, id[1])
		}
	}
	var passing, units []lang.Unit
	timed := map[string]bool{}
	for _, u := range s.cov.Units {
		if runs(u.Package) {
			units = append(units, u)
			timed[lang.TopTest(u.Test)], timed[u.Test] = true, true
		}
		if runs(u.Package) && s.passes(u) {
			passing = append(passing, u)
		}
	}
	// The run of only them (#1287), by their map times (#1367), or the
	// package's if the map does not know one (roborev 891); the timeout if
	// the map has none of them or one has no time.
	limit, cpu := runner.UnitsLimit(s.c, passing).UnitTimeout, runner.CPULimit(passing)
	for _, name := range tests {
		if !timed[name] {
			limit, cpu = runner.UnitsLimit(s.c, units).UnitTimeout, runner.CPULimit(units)
		}
	}
	if len(passing) == 0 || limit == 0 {
		limit, cpu = s.c.TestTimeout, 0
	}
	c := Choice{Tests: tests, Limit: limit, CPULimit: cpu, Whole: why}
	if s.noMap != "" { // an empty map, not one where no unit ran funcs
		c.Whole = "no map: " + s.noMap
	}
	s.c.Emit(domainevent.TestsSelected{Package: pkg, Whole: c.Whole})
	return c
}

// limit is the mutant's limit for the chosen tests: theirs by the map
// (#1066), as a slow test that does not run funcs never runs the mutant.
// If one has no time in the map, it is the package's limit, or the timeout
// if a unit of the package has no time either: a cut-short mutant counts as
// detected. Beside it, the CPU limit by the same units' map CPU times
// (#1439); none with the timeout.
func (s Selection) limit(tests map[string]bool, runs func(string) bool) (time.Duration, time.Duration) {
	var chosen, units []lang.Unit
	timed := map[string]bool{}
	for _, u := range s.cov.Units {
		if runs(u.Package) {
			units = append(units, u)
			timed[lang.TopTest(u.Test)], timed[u.Test] = true, true
		}
		if runs(u.Package) && (tests[lang.TopTest(u.Test)] || tests[u.Test]) {
			chosen = append(chosen, u)
		}
	}
	limit, cpu := runner.UnitsLimit(s.c, chosen).UnitTimeout, runner.CPULimit(chosen) // 0: a chosen unit has no time
	for name := range tests {
		if !timed[name] { // one the edit adds
			limit = 0
		}
	}
	if limit == 0 { // the package's: a test as slow as its tests together is cut short (#1066, #1367)
		limit, cpu = runner.UnitsLimit(s.c, units).UnitTimeout, runner.CPULimit(units)
	}
	if limit == 0 { // a unit of the package has no time
		limit, cpu = s.c.TestTimeout, 0
	}
	return limit, cpu
}
