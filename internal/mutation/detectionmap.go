package mutation

import (
	"context"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/semaphore"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// testIDer is a language adapter that gives each test an id for the
// detection map (#656).
type testIDer interface {
	TestIDs(pkg, testOnly []lang.Shape) map[string]string
}

// detection is a mutant of a function in the detection map, and whether
// its package's tests detected it.
type detection struct {
	Mutant   lang.Mutant
	Detected bool
}

// PassOneMappedBy is PassOneBy through the detection map (#657, Q94), with
// s's choice of tests for each run (#1362). A function's mutants that a
// finished mutation run answered, under the same production code (that in
// the reach of its package's tests, where s knows it: #1389) and with the
// same tests in its package, take that answer without a run. The other
// functions of a package run in one call, and their answers are kept; if a
// rerun alone of that call fails, so are those of its functions whose
// mutants all have a verdict in the helper's report (#1605). A package's
// tests are what s's run of it runs, so a test edit elsewhere
// keeps them. The whole package, an adapter without test ids or a test
// file of the package that does not parse runs as PassOneBy, as does a
// package whose choice runs no test (#1236): nothing runs to store. The
// packages run in pass one's slots (#1427), their mutants kept in package
// order.
func PassOneMappedBy(vcs vcs.VCS, targets map[string]cycle.Target, l lang.Language, s Selection, c runner.Config, root string, mutated map[string]string, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	c, slots := slotsOf(l, c)
	return passOneMappedIn(vcs, targets, l, slots, c, root, mutated, mappedRuns{
		none:   s.choosesNone,
		reach:  s.reachDirs,
		leaves: s.leaves,
		mapped: func(oc *outcomes.Check, pkg string, names []string, ids string, production map[string]string) ([]lang.Mutant, string) {
			return mappedPackageOf(l, c, oc, root, pkg, names, ids, mutated, production, keep, mappedRun{
				argv: func(f string) []string {
					argv, _ := keyed(s.run(pkg, []string{f})).Mutation(pkg, []string{f})
					return argv
				},
				survivors: s.l.ParseSurvivors,
				setReport: func(parse func([]byte) ([]lang.Mutant, error), miss []string) (map[lang.Mutant]bool, []byte, string) {
					return setByHelperReport(vcs, l, s, c, parse, root, pkg, mutated, miss)
				},
			})
		},
		plain: func(pkg string, t cycle.Target) ([]lang.Mutant, string) {
			return PassOneBy(vcs, map[string]cycle.Target{pkg: t}, l, s, c, root, mutated, keep)
		},
	})
}

// leaves says whether the file path leaves the key of package dir pkg,
// whose tests link dirs: a built file outside them is no input (#1389),
// unless it is vendored or a test of pkg read it (#1528), nor is an embedded
// one, built or not, below no linked dir, that no unit of pkg covers
// (#1913). Built unknown: only those leave.
func (s Selection) leaves(pkg, path string, dirs map[string]bool) bool {
	out := s.f.Built[path]
	if slices.Contains(s.f.Map.Unseen, path) {
		out = !belowLinked(path, dirs) && !s.coversEmbedded(pkg, path)
	}
	return out && !dirs[filepath.Dir(path)] && !vendored(s.l, path) && !s.reads(pkg, path)
}

// belowLinked says whether dirs has a dir above the file path, up to the
// root. The package embedding a file is in one of them, so tests linking
// none don't link it. Coverage can't say so: a mutant can take the branch
// that uses the file, which no unmutated run took (#1913).
func belowLinked(path string, dirs map[string]bool) bool {
	for path != "." {
		path = filepath.Dir(path)
		if dirs[path] {
			return true
		}
	}
	return false
}

// coversEmbedded says whether a unit of package dir pkg covers the embedded
// file path (Q105), or may have read it: one with no read record (#1528).
func (s Selection) coversEmbedded(pkg, path string) bool {
	runs := runsIn(s.f.Map, pkg, s.l)
	return slices.ContainsFunc(s.f.Embedded[path], func(u lang.Unit) bool { return runs(u.Package) }) ||
		slices.ContainsFunc(s.f.Map.Units, func(u lang.Unit) bool { return runs(u.Package) && u.Read == nil })
}

// keyed is mutator m for a store key: a run of some tests with no limit
// (Q84's 0), so a measured limit leaves no trace in the key (#1743); the
// run itself keeps its limit. Any other m is its own key.
func keyed(m lang.Language) lang.Language {
	if r, ok := m.(running); ok {
		return running{Language: r.Language, t: r.t, tests: r.tests}
	}
	return m
}

// mappedRuns are a mapped pass one's runs of a package: none says whether
// its run of names runs no test, reach gives the dirs its tests link (nil:
// unknown), leaves says whether a file leaves the key of a package whose
// tests link dirs, mapped runs names through the detection map, and plain
// runs the package as PassOneBy.
type mappedRuns struct {
	none   func(pkg string, names []string) bool
	reach  func(pkg string) map[string]bool
	leaves func(pkg, path string, dirs map[string]bool) bool
	mapped func(oc *outcomes.Check, pkg string, names []string, ids string, production map[string]string) ([]lang.Mutant, string)
	plain  func(pkg string, t cycle.Target) ([]lang.Mutant, string)
}

// passOneMappedIn is PassOneMappedBy with r's runs of each package, each
// run in one of slots (#1427).
func passOneMappedIn(vcs vcs.VCS, targets map[string]cycle.Target, l lang.Language, slots *semaphore.Weighted, c runner.Config, root string, mutated map[string]string, r mappedRuns) ([]lang.Mutant, string) {
	ider, ok := l.(testIDer)
	test := func(path string) bool { return l.Classify(path) == lang.Test }
	oc := c.Outcomes.Start(vcs, c).Production(test)
	production := maps.Clone(mutated)
	maps.DeleteFunc(production, func(path, _ string) bool { return test(path) })
	pkgs := slices.Sorted(maps.Keys(targets))
	mores, problems := make([][]lang.Mutant, len(pkgs)), make([]string, len(pkgs))
	packagesIn(slots, len(pkgs), func(i int) {
		pkg := pkgs[i]
		t := targets[pkg]
		names := t.Funcs
		if t.Whole {
			names = nil
		}
		ids, mapped := "", ok && len(names) > 0
		if r.none(pkg, names) {
			mapped = false // no test runs, so nothing to store: PassOneBy lists the mutants (#1236)
		}
		if mapped {
			ids, mapped = testIDs(l, ider, root, pkg, mutated)
		}
		if mapped {
			pc, pp := oc, production
			if dirs := r.reach(pkg); dirs != nil { // a file no test of pkg uses is no input, the edit's too
				out := func(path string) bool { return r.leaves(pkg, path, dirs) }
				pc, pp = oc.Production(out), maps.Clone(production)
				maps.DeleteFunc(pp, func(path, _ string) bool { return out(path) })
			}
			mores[i], problems[i] = r.mapped(pc, pkg, names, ids, pp)
		} else {
			mores[i], problems[i] = r.plain(pkg, t)
		}
	})
	var left []lang.Mutant
	for i := range pkgs {
		if problems[i] != "" {
			return nil, problems[i]
		}
		left = append(left, mores[i]...)
	}
	return left, ""
}

// passOnePackages is how many packages pass one runs at once (#1427). Not
// GOMAXPROCS: each Go helper already runs one mutant per core, so 12
// packages on 12 cores would stretch a CPU-bound mutant's wall time about
// 12× (#1047's spike: 3.1× at 12 runs on 12 cores), past its 4× wall
// limit long before its CPU limit, and cost it a rerun alone. With two,
// one package builds or type-checks while the other runs its mutants.
// Raise it only once the metrics show the wall-timeout reruns stay rare.
const passOnePackages = 2

// slotsOf is c carrying pass one's package slots for l, and the slots its
// packages take (#1427): passOnePackages new ones for a lang.Resolver,
// whose wall timeouts rerun alone; none for another adapter, whose packages
// run one at a time (Q106). A pass one inside another's package (c.Slots
// set) runs in that package's slot and takes none: the slots' queue would
// deadlock it behind a rerun alone waiting for that very slot.
func slotsOf(l lang.Language, c runner.Config) (runner.Config, *semaphore.Weighted) {
	if c.Slots != nil {
		return c, nil
	}
	if _, ok := l.(lang.Resolver); ok {
		c.Slots = semaphore.NewWeighted(passOnePackages)
	}
	return c, c.Slots
}

// packagesIn calls run(0..n-1), one per package of pass one: each holding
// one of slots while it runs, or one at a time without slots (#1427).
func packagesIn(slots *semaphore.Weighted, n int, run func(i int)) {
	if slots == nil {
		runner.Parallel(n, 1, run)
		return
	}
	runner.Parallel(n, n, func(i int) {
		_ = slots.Acquire(context.Background(), 1) // no cancel: never fails
		defer slots.Release(1)
		run(i)
	})
}

// alone runs f, a rerun alone of a package of pass one under c, under
// Q77's lock and, in a parallel pass one, with no other package running
// (#1427): the package gives up its slot, waits for every slot and keeps
// one again after f. It never takes the slots while it holds one, which
// would wait for itself.
func alone(c runner.Config, f func()) {
	if c.Slots != nil {
		c.Slots.Release(1)
		_ = c.Slots.Acquire(context.Background(), passOnePackages) // no cancel: never fails
		defer c.Slots.Release(passOnePackages - 1)
	}
	runner.Alone.Lock()
	defer runner.Alone.Unlock()
	f()
}

// vendored says whether path is in l's vendor folder (VendorOf): a
// dependency's file stays in every key (#1389, D3).
func vendored(l lang.Language, path string) bool {
	for _, v := range runner.VendorOf(l) {
		if rel, _ := filepath.Rel(v, path); filepath.IsLocal(rel) {
			return true
		}
	}
	return false
}

// mappedRun is how mappedPackageOf runs a package: argv is the mutation
// run of function f alone, its answer's key; survivors reads a run's
// report; setReport runs the functions funcs, its report read by parse,
// and gives beside a problem the report the run read before it (#1605).
type mappedRun struct {
	argv      func(f string) []string
	survivors func([]byte) ([]lang.Mutant, error)
	setReport func(parse func([]byte) ([]lang.Mutant, error), funcs []string) (map[lang.Mutant]bool, []byte, string)
}

// mappedPackageOf is pass one of the functions funcs of package pkg through
// the detection map oc, with r's runs: production are mutated's production
// files, ids the package's test ids. It gives the mutants on lines keep
// accepts that no test of pkg detects. A function's answer is keyed on
// r's argv for it alone, with its test selection (#1237) and no limit
// (#1743): a run of other tests is another answer. The key is per function, not per run,
// so a run of another set of functions takes each one's answer (#657).
func mappedPackageOf(l lang.Language, c runner.Config, oc *outcomes.Check, root, pkg string, funcs []string, ids string, mutated, production map[string]string, keep func(lang.Mutant) bool, r mappedRun) ([]lang.Mutant, string) {
	keys := map[string][]string{} // asked once: a selecting mutator may load the coverage map for each (roborev 522)
	for _, f := range funcs {
		keys[f] = append([]string{"detection map, pass one", pkg, f, ids}, r.argv(f)...)
	}
	command := func(f string) outcomes.Command {
		return func(func([]lang.Unit) time.Duration) []string { return keys[f] }
	}
	var all []lang.Mutant
	var miss []string
	for _, f := range funcs {
		var ds []detection
		b, _ := oc.Report(production, command(f))
		if json.Unmarshal(b, &ds) != nil { // a miss has no bytes
			c.LogLine("store miss", "store", "map pass one", "argv", command(f)(nil)) // the hit rate's other half
			miss = append(miss, f)
			continue
		}
		c.LogLine("store hit", "store", "map pass one", "argv", command(f)(nil))
		for _, d := range ds {
			if !d.Detected {
				all = append(all, d.Mutant)
			}
		}
	}
	if len(miss) > 0 {
		var detected []lang.Mutant
		both := func(b []byte) ([]lang.Mutant, error) {
			d, _ := l.ParseMutation(b) // the report ParseSurvivors reads
			detected = append(detected, d...)
			return r.survivors(b)
		}
		set, report, problem := r.setReport(both, miss)
		if problem != "" {
			if by, ok := knownByFunction(l, root, mutated, miss, report, r.survivors); ok {
				for f, ds := range by {
					b, _ := json.Marshal(ds) // a struct of strings, ints and a bool: no error
					oc.PutReport(production, command(f), b)
				}
			}
			return nil, problem
		}
		survived := slices.Collect(maps.Keys(set))
		if by, ok := byFunction(l, root, mutated, miss, detected, survived); ok {
			for f, ds := range by {
				b, _ := json.Marshal(ds) // a struct of strings, ints and a bool: no error
				oc.PutReport(production, command(f), b)
			}
		}
		all = append(all, survived...)
	}
	var left []lang.Mutant
	for _, m := range all {
		if keep(m) {
			left = append(left, m)
		}
	}
	return left, ""
}

// knownByFunction is byFunction of report b of a run with a problem
// (#1605), with only the functions whose mutants all have a verdict in it:
// a function with a timed-out mutant (l's PassOneStats) or an unconfirmed
// one (l's ParseUnconfirmed) is left out. Not ok without a report, if a
// list does not read, or if byFunction is not ok for either.
func knownByFunction(l lang.Language, root string, files map[string]string, funcs []string, b []byte, survivors func([]byte) ([]lang.Mutant, error)) (map[string][]detection, bool) {
	if b == nil {
		return nil, false
	}
	detected, _ := l.ParseMutation(b) // read as the run without a problem reads it
	survived, err := survivors(b)
	if err != nil {
		return nil, false
	}
	var unsure []lang.Mutant
	if u, ok := l.(lang.Unconfirmer); ok {
		ms, err := u.ParseUnconfirmed(b)
		if err != nil {
			return nil, false
		}
		unsure = ms
	}
	if po, ok := l.(lang.PassOner); ok {
		unsure = append(unsure, po.PassOneStats(b).TimedOut...)
	}
	by, ok := byFunction(l, root, files, funcs, detected, survived)
	out, sure := byFunction(l, root, files, funcs, unsure, nil)
	if !ok || !sure {
		return nil, false
	}
	for f, ds := range out {
		if len(ds) > 0 {
			delete(by, f)
		}
	}
	return by, true
}

// byFunction groups a run's mutants by the function of funcs each is in,
// with files in place; not ok if one is in none of them (outside any
// function, its file unreadable).
func byFunction(l lang.Language, root string, files map[string]string, funcs []string, detected, survived []lang.Mutant) (map[string][]detection, bool) {
	by := map[string][]detection{}
	for _, f := range funcs {
		by[f] = []detection{}
	}
	for i, m := range slices.Concat(detected, survived) {
		file := filepath.Clean(m.File)
		src, ok := files[file]
		if !ok {
			b, _ := os.ReadFile(filepath.Join(root, file)) // unreadable: it names no function
			src = string(b)
		}
		names, _ := l.ChangedFuncs([]byte(src), map[int]bool{m.Line: true}) // unparsable: no name
		if len(names) != 1 || by[names[0]] == nil {
			return nil, false
		}
		by[names[0]] = append(by[names[0]], detection{m, i < len(detected)})
	}
	return by, true
}

// testIDs are the ids of the tests of package dir pkg, with files in place,
// as one string; not ok if one of its test files does not parse.
func testIDs(l lang.Language, ider testIDer, root, pkg string, files map[string]string) (string, bool) {
	ids, ok := packageTestIDs(l, ider, root, pkg, files)
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(ids)) {
		b.WriteString(name + "=" + ids[name] + "\n")
	}
	return b.String(), ok
}

// reachIDer is a testIDer whose ids hash only the test code each test
// reaches (#699), from the package's test files by path; not ok if one
// does not parse.
type reachIDer interface {
	ReachTestIDs(srcs map[string]string, testOnly []lang.Shape) (map[string]string, bool)
}

// packageTestIDs are testIDs by test name, by reach where the adapter
// offers it, with the test-only packages' code in every id; nil and not ok
// if a test file does not parse.
func packageTestIDs(l lang.Language, ider testIDer, root, pkg string, files map[string]string) (map[string]string, bool) {
	srcs := sources(root, pkg, files)
	testOnly := testOnlyShapes(l, root, files)
	if r, ok := ider.(reachIDer); ok {
		maps.DeleteFunc(srcs, func(path, _ string) bool { return l.Classify(path) != lang.Test })
		return r.ReachTestIDs(srcs, testOnly)
	}
	var shapes []lang.Shape
	for _, path := range slices.Sorted(maps.Keys(srcs)) {
		if l.Classify(path) != lang.Test {
			continue
		}
		s, err := l.Shape([]byte(srcs[path]))
		if err != nil {
			return nil, false
		}
		shapes = append(shapes, s)
	}
	return ider.TestIDs(shapes, testOnly), true
}

// sources are the files of package dir dir by path, with files in place.
func sources(root, dir string, files map[string]string) map[string]string {
	srcs := map[string]string{}
	entries, _ := os.ReadDir(filepath.Join(root, dir)) // unreadable: the mutation run fails on it
	for _, e := range entries {
		b, _ := os.ReadFile(filepath.Join(root, dir, e.Name())) // unreadable: it does not parse
		srcs[filepath.Join(dir, e.Name())] = string(b)
	}
	for path, src := range files {
		if filepath.Dir(path) == dir {
			srcs[path] = src
		}
	}
	return srcs
}

// testOnlyShapes are the shapes of the code of every test-only package
// (Q93, the ones the check decided for the tree it judges, #1684), with
// files in place, by path: every test may use them (#1011). Their own tests
// are left out: no other package's test binary holds them.
func testOnlyShapes(l lang.Language, root string, files map[string]string) []lang.Shape {
	var dirs []string // an adapter that lists none: no test-only package known
	if t, ok := l.(lang.TestPackager); ok {
		dirs = t.TestPackages()
		l = t.WithTestPackages(nil) // the raw kind: a test package's code is its production
	}
	var shapes []lang.Shape
	for _, dir := range dirs {
		srcs := sources(root, dir, files)
		for _, path := range slices.Sorted(maps.Keys(srcs)) {
			if l.Classify(path) == lang.Production {
				s, _ := l.Shape([]byte(srcs[path])) // unparsable: an empty shape; the mutation run fails on it
				shapes = append(shapes, s)
			}
		}
	}
	return shapes
}
