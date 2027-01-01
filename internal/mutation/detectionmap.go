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
// its package's tests detected it: Test is the test that caught it, "" if
// the adapter names none, and Unbuilt says that it does not compile, so no
// test ran on it (#2133). Read is what its runs read (#2068), nil without a
// record.
type detection struct {
	Mutant   lang.Mutant
	Detected bool
	Unbuilt  bool        `json:",omitempty"`
	Test     string      `json:",omitempty"`
	Read     *lang.Reads `json:",omitempty"`
}

// unnamed says that a test caught d, and no name says which (#2133).
func (d detection) unnamed() bool { return d.Detected && !d.Unbuilt && d.Test == "" }

// answer is what the detection map stores for a function (#2133): its
// mutants, and by name the ids of the tests its run chose. The ids are held
// once for the function. That is sound too for a mutant that ran against
// fewer of them (#1094): with the same id and the same production code, a
// test that did not reach the mutant's line still does not. For an adapter
// that is no lang.CatchNamer Tests is empty: the key holds the ids.
type answer struct {
	Tests   map[string]string `json:",omitempty"`
	Mutants []detection
}

// holds says whether a still answers each of its mutants if the tests now,
// ids by name, would run on it (#2133). The test that caught a mutant is
// trusted while it is unchanged, with the same data sets where the run chose
// only some (#2134); a mutant caught by no named test needs the
// same tests, one not caught needs that no test is new or changed, and one
// that does not compile needs nothing.
func (a answer) holds(now map[string]string) bool {
	return !slices.ContainsFunc(a.Mutants, func(d detection) bool { return !a.keeps(d, now) })
}

// keeps says whether a still answers its mutant d if the tests now would run
// on it, by the rule of holds.
func (a answer) keeps(d detection, now map[string]string) bool {
	of := func(tests map[string]string, top string) map[string]string {
		out := maps.Clone(tests)
		maps.DeleteFunc(out, func(name, _ string) bool { return lang.TopTest(name) != top })
		return out
	}
	switch {
	case d.Unbuilt:
		return true
	case d.Test != "":
		was := of(a.Tests, d.Test)
		return len(was) > 0 && maps.Equal(was, of(now, d.Test))
	case d.Detected:
		return maps.Equal(a.Tests, now)
	default:
		return len(a.fresh(now)) == 0
	}
}

// fresh are the names of the tests now that did not run for a or changed
// since.
func (a answer) fresh(now map[string]string) []string {
	var names []string
	for _, name := range slices.Sorted(maps.Keys(now)) {
		if id, ran := a.Tests[name]; !ran || id != now[name] {
			names = append(names, name)
		}
	}
	return names
}

// PassOneMappedBy is PassOneBy through the detection map (#657, Q94), with
// s's choice of tests for each run (#1362). A function's mutants that a
// finished mutation run answered, under the same production code (that in
// the reach of its package's tests, where s knows it: #1389) and with the
// same tests in its package, take that answer without a run. With an l that
// names the test that caught a mutant (lang.CatchNamer), the answer holds the
// tests, and is taken as long as each of its mutants allows it (answer.holds,
// #2133). Of an answer that is not taken whole, the mutants that it keeps are
// taken, and only the others run (#2135); a new answer replaces it. The other
// functions of a package run in one call, and their answers are kept: those
// of the functions whose mutants all have a verdict in the helper's report
// (#1605) before the reruns alone, which may be cut off (#2141). A package's
// tests are what s's run of it runs, so a test edit elsewhere
// keeps them. The whole package, an adapter without test ids or a test
// file of the package that does not parse runs as PassOneBy, as does a
// package whose choice runs no test (#1236) or that has none (#2130): nothing
// runs to store. The packages run in pass one's slots (#1427), their mutants
// kept in package order.
func PassOneMappedBy(broker runner.MapsBroker, vcs vcs.VCS, targets map[string]cycle.Target, l lang.Language, s Selection, c runner.Config, root string, mutated map[string]string, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	c, slots := slotsOf(l, c)
	return passOneMappedIn(vcs, targets, l, slots, c, root, mutated, mappedRuns{
		none: func(pkg string, names []string) bool {
			_, checks := s.checker(l, c, pkg)
			return checks || s.choosesNone(pkg, names)
		},
		mapped: func(oc *outcomes.Check, pkg string, names []string, ids map[string]string, production map[string]string) ([]lang.Mutant, string) {
			partial := func(sp spared, known func([]byte), parse func([]byte) ([]lang.Mutant, error), miss []string) (map[lang.Mutant]bool, string) {
				return setBySparing(sp, known, broker.For(vcs, l, c), vcs, l, s, c, parse, root, pkg, mutated, miss)
			}
			r := mappedRun{
				argv: func(f string) []string {
					argv, _ := keyed(s.run(pkg, []string{f})).Mutation(pkg, []string{f})
					return argv
				},
				survivors: s.l.ParseSurvivors,
				set: func(known func([]byte), parse func([]byte) ([]lang.Mutant, error), miss []string) (map[lang.Mutant]bool, string) {
					return partial(spared{}, known, parse, miss)
				},
			}
			if dirs := s.reachDirs(pkg); dirs != nil { // a file that leaves is no input (#1389), the edit's too, unless a test read it (#1528)
				read := s.reads(pkg)
				out := func(path string) bool { return leaves(l, s.f.Built, dirs, path) && !read[path] }
				inReach := maps.Clone(production)
				maps.DeleteFunc(inReach, func(path, _ string) bool { return out(path) })
				r.reach = &answers{key: "reach", oc: oc.Production(out), production: inReach, fresh: s.freshReads(pkg)}
			}
			inKey := idLines(ids)
			if _, ok := l.(lang.CatchNamer); ok { // the answer holds the ids and the choice of tests (#2133)
				inKey = ""
				r.argv = func(f string) []string {
					argv, _ := s.l.Mutation(pkg, []string{f})
					return argv
				}
				r.tests = func(funcs []string) (map[string]string, bool) { return s.chosenIDs(pkg, funcs, ids) }
				_, helps := l.(lang.PassOner)
				_, lists := l.(lang.Partitioner)
				if helps && lists && c.PassOne { // the helper runs single mutants, by the listing (#2135)
					r.partial = partial
				}
			}
			if _, ok := l.(lang.TestCaller); ok {
				var why string
				if r.functions, why = s.functionAnswers(oc, pkg, mutated, production); why != "" {
					c.LogLine("functions key not used", "package", pkg, "why", why)
				}
			}
			return mappedPackageOf(l, c, oc, root, pkg, names, inKey, mutated, production, keep, r)
		},
		plain: func(pkg string, t cycle.Target) ([]lang.Mutant, string) {
			return PassOneBy(broker, vcs, map[string]cycle.Target{pkg: t}, l, s, c, root, mutated, keep)
		},
	})
}

// chosenIDs are the ids, by name, of the tests that s's run of functions
// funcs of package pkg runs, ids being those of all its tests (#2133); not ok
// if one has none, as a test of another package: nobody can say later whether
// it changed.
func (s Selection) chosenIDs(pkg string, funcs []string, ids map[string]string) (map[string]string, bool) {
	r, ok := s.run(pkg, funcs).(running)
	if !ok {
		return ids, true // every test of the package
	}
	chosen := map[string]string{}
	for _, name := range r.tests {
		id, ok := ids[lang.TopTest(name)]
		if !ok {
			return nil, false
		}
		chosen[name] = id
	}
	return chosen, true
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
// its run of names runs no test, mapped runs names through the detection map,
// and plain runs the package as PassOneBy.
type mappedRuns struct {
	none   func(pkg string, names []string) bool
	mapped func(oc *outcomes.Check, pkg string, names []string, ids map[string]string, production map[string]string) ([]lang.Mutant, string)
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
		var ids map[string]string
		mapped := ok && len(names) > 0
		if r.none(pkg, names) {
			mapped = false // no test runs, so nothing to store: PassOneBy lists the mutants (#1236)
		}
		if mapped {
			ids, mapped = packageTestIDs(l, ider, root, pkg, mutated)
		}
		if mapped {
			mores[i], problems[i] = r.mapped(oc, pkg, names, ids, production)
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
// report; set runs the functions funcs, its report read by parse, and gives
// known the pass-one helper's report before the reruns alone (#2141);
// functions keeps the answers under the key of the functions that the tests
// could call (#2069), and reach under the key of what the package's tests reach
// (#1391), each nil if that is unknown. tests are the ids of the tests that a run of funcs
// chooses, which the answer of a function holds (#2133), not ok if one has no
// id; nil for an adapter that names no test: argv and the ids in the key say
// them. partial is set without the mutants and tests that the answers spare it
// (#2135); nil if the adapter runs a function only whole.
type mappedRun struct {
	functions *answers
	reach     *answers
	argv      func(f string) []string
	tests     func(funcs []string) (map[string]string, bool)
	survivors func([]byte) ([]lang.Mutant, error)
	set       func(known func(report []byte), parse func([]byte) ([]lang.Mutant, error), funcs []string) (map[lang.Mutant]bool, string)
	partial   func(sp spared, known func(report []byte), parse func([]byte) ([]lang.Mutant, error), funcs []string) (map[lang.Mutant]bool, string)
}

// place is where the answer of one function can be: the answers under one key,
// and how this key keeps the one of the function (#2069).
type place struct {
	answers
	under
}

// command is the command of p's key for a function whose run has key argv.
func (p place) command(argv []string) outcomes.Command {
	return func(func([]lang.Unit) time.Duration) []string { return slices.Concat(argv, p.code) }
}

// holds is answer.holds for an answer a under u's key (#2069).
func (u under) holds(a answer) bool {
	return a.holds(u.tests) && !slices.ContainsFunc(a.Mutants, func(d detection) bool { return !u.keeps(a, d) })
}

// keeps is answer.keeps for an answer a under u's key. A mutant that does not
// compile may compile after a change of the signature of a callee. Where the
// key does not hold each function, such a mutant is kept only while a test that
// could call its function is unchanged (#2069).
func (u under) keeps(a answer, d detection) bool {
	if d.Unbuilt && u.could != nil {
		for test, value := range u.tests {
			if a.Tests[test] == value && u.could(test) {
				return true
			}
		}
		return false
	}
	return a.keeps(d, u.tests)
}

// places are where the answer of function f of package pkg can be, the
// narrowest key first, ids being those of its chosen tests. tree keeps the
// answers under the key of the whole tree.
func (r mappedRun) places(c runner.Config, pkg, f string, ids map[string]string, tree answers) []place {
	var ps []place
	for _, a := range []*answers{r.functions, r.reach, &tree} {
		switch {
		case a == nil:
		case a.of == nil:
			ps = append(ps, place{*a, under{tests: ids}})
		default:
			u, why := a.of(f, ids)
			if why != "" {
				c.LogLine(a.key+" key not used", "package", pkg, "function", f, "why", why)
				continue
			}
			ps = append(ps, place{*a, u})
		}
	}
	return ps
}

// answerIn is the answer of the function whose run has key argv that holds in
// the first of places, and how it is kept; hit says that one holds. If none
// does, it is the one that keeps the most mutants, of the narrowest key if two
// keep as many (#2069).
func answerIn(c runner.Config, places []place, argv []string) (best answer, by under, hit bool) {
	most := -1
	for _, p := range places {
		var found answer
		b, whose, _ := p.oc.ReportFrom(p.production, p.command(argv))
		if json.Unmarshal(b, &found) != nil { // a miss has no bytes
			continue
		}
		if _, why := p.unfit(found.Mutants); why != "" { // the tests read something else now
			continue
		}
		if p.holds(found) {
			logHit(c, "map pass one", whose, "key", p.key, "argv", argv)
			return found, p.under, true
		}
		n := 0
		for _, d := range found.Mutants {
			if p.keeps(found, d) {
				n++
			}
		}
		if n > most {
			best, by, most = found, p.under, n
		}
	}
	return best, by, false
}

// mappedPackageOf is pass one of the functions funcs of package pkg through
// the detection map oc, with r's runs: production are mutated's production
// files, ids the package's test ids as the key has them. It gives the mutants
// on lines keep accepts that no test of pkg detects. A function's answer is
// keyed on r's argv for it alone, with its test selection (#1237) and no limit
// (#1743): a run of other tests is another answer. With r.tests, the ids and
// the selection are in the answer and not in the key (#2133): it counts while
// it holds. Of a function whose answer does not, r.partial runs only the
// mutants that need it (#2135): those that the answer keeps join the results of
// the run, in what it gives and in the new answer; without r.partial the
// function runs whole. A function with a chosen test without an id is neither read nor
// stored; one with a mutant caught by no named test is not stored if the run
// of all missed functions chose other tests than its own. The key is per
// function, not per run, so a run of another set of functions takes each
// one's answer (#657). An answer is under the key of r.functions or of r.reach
// only if none of its mutants read something that this key does not cover, and
// each has a record; if it is not, the metrics say why (#2068). An answer under
// the key of r.functions is also under the narrowest other key that it fits: the
// answer of a later tree can replace the first one (#2069).
func mappedPackageOf(l lang.Language, c runner.Config, oc *outcomes.Check, root, pkg string, funcs []string, ids string, mutated, production map[string]string, keep func(lang.Mutant) bool, r mappedRun) ([]lang.Mutant, string) {
	keys := map[string][]string{} // asked once: a selecting mutator may load the coverage map for each (roborev 522)
	for _, f := range funcs {
		keys[f] = append([]string{"detection map, pass one", pkg, f, ids}, r.argv(f)...)
	}
	places := map[string][]place{} // by function
	var all []lang.Mutant
	var miss []string
	var kept, detected []detection // of the answers that hold, and of the run
	again, newOnly := 0, 0         // the mutants that run again, against their tests and against new ones only
	sp := spared{map[string]bool{}, map[string][]string{}}
	held := map[string][]detection{} // by missed function: the mutants its answer keeps
	was := map[string]*lang.Reads{}  // by mutant of sp.only: what its earlier runs read (#2068)
	take := func(ds []detection) {
		kept = append(kept, ds...)
		for _, d := range ds {
			if !d.Detected {
				all = append(all, d.Mutant)
			}
		}
	}
	tests := map[string]map[string]string{} // by function; none if a test has no id
	for _, f := range funcs {
		now, known := map[string]string(nil), true
		if r.tests != nil {
			now, known = r.tests([]string{f})
		}
		places[f] = r.places(c, pkg, f, now, answers{key: "tree", oc: oc, production: production})
		var a answer
		var by under
		hit := false
		if known {
			tests[f] = now
			a, by, hit = answerIn(c, places[f], keys[f])
		}
		if !hit {
			c.LogLine("store miss", "store", "map pass one", "key", places[f][0].key, "argv", keys[f]) // the hit rate's other half
			miss = append(miss, f)
			for _, d := range a.Mutants {
				switch {
				case r.partial != nil && by.keeps(a, d):
					sp.kept[d.Mutant.ID] = true
					held[f] = append(held[f], d)
				case r.partial != nil && !d.Detected:
					sp.only[d.Mutant.ID] = a.fresh(by.tests)
					was[d.Mutant.ID] = d.Read
					newOnly++
				default:
					again++
				}
			}
			take(held[f])
			continue
		}
		take(a.Mutants)
	}
	if len(miss) > 0 {
		read := map[string]*lang.Reads{} // by mutant: what its run read (#2068)
		both := func(b []byte) ([]lang.Mutant, error) {
			detected = append(detected, detections(l, b)...) // the report ParseSurvivors reads
			maps.Copy(read, mutantReads(l, b))
			return r.survivors(b)
		}
		// The run has the tests chosen for all of miss: one that f did not choose
		// may have caught a mutant of f, and without its name f's answer can't
		// say so (#2133).
		sound := func(f string, ds []detection) bool {
			if r.tests == nil || !slices.ContainsFunc(ds, detection.unnamed) {
				return true
			}
			chosen, _ := r.tests(miss) // one without an id: nil, which no function with a catch chose
			return maps.Equal(chosen, tests[f])
		}
		told := map[string]bool{} // by key and function, the lines that say why: the known report and the whole one store both
		store := func(by map[string][]detection) {
			for _, f := range slices.Sorted(maps.Keys(by)) { // the lines below in a fixed order
				ds := by[f]
				if _, ok := tests[f]; !ok || !sound(f, ds) {
					continue
				}
				for i, d := range ds {
					if earlier, ok := was[d.Mutant.ID]; ok {
						ds[i].Read = joined(earlier, d.Read)
					}
				}
				ds = append(ds, held[f]...)
				for _, p := range places[f] { // the last is the tree: every answer fits
					if id, why := p.unfit(ds); why != "" {
						if !told[p.key+" "+f] {
							told[p.key+" "+f] = true
							c.LogLine(p.key+" key not used", "package", pkg, "function", f, "mutant", id, "why", why)
						}
						continue
					}
					b, _ := json.Marshal(answer{p.under.tests, ds}) // strings, ints and bools: no error
					p.oc.PutReport(p.production, p.command(keys[f]), b)
					if p.of == nil { // the narrowest key that is not of the functions (#2069)
						break
					}
				}
			}
		}
		known := func(report []byte) {
			if by, ok := knownByFunction(l, root, mutated, miss, report, r.survivors); ok {
				store(by)
			}
		}
		run := r.set
		if sp.any() {
			run = func(known func([]byte), parse func([]byte) ([]lang.Mutant, error), funcs []string) (map[lang.Mutant]bool, string) {
				return r.partial(sp, known, parse, funcs)
			}
		}
		set, problem := run(known, both, miss)
		if problem != "" {
			return nil, problem
		}
		// A whole report, of the wrapper or of the store, has the kept mutants too: their answer stays (#2135).
		detected = slices.DeleteFunc(detected, func(d detection) bool { return sp.kept[d.Mutant.ID] })
		survived := slices.DeleteFunc(slices.Collect(maps.Keys(set)), func(m lang.Mutant) bool { return sp.kept[m.ID] })
		if by, ok := byFunction(l, root, mutated, miss, slices.Concat(detected, undetected(survived, read))); ok {
			store(by)
		}
		all = append(all, survived...)
	}
	if r.tests != nil {
		unnamed := 0
		for _, d := range slices.Concat(kept, detected) {
			if d.unnamed() {
				unnamed++
			}
		}
		c.LogLine("detection map", "package", pkg, "kept", len(kept), "again", again, "newOnly", newOnly, "unnamed", unnamed)
	}
	var left []lang.Mutant
	for _, m := range all {
		if keep(m) {
			left = append(left, m)
		}
	}
	return left, ""
}

// detections are the mutants that report b says were detected, each with the
// test that caught it, if l is a lang.CatchNamer, and whether l's type check
// took it out (#2133). A report that does not read has none.
func detections(l lang.Language, b []byte) []detection {
	var by map[string]string
	if n, ok := l.(lang.CatchNamer); ok {
		by = n.CaughtBy(b)
	}
	unbuilt := map[string]bool{}
	if po, ok := l.(lang.PassOner); ok {
		for _, m := range po.PassOneStats(b).TypeCheckRemovedMutants {
			unbuilt[m.ID] = true
		}
	}
	ms, _ := l.ParseMutation(b) // read as the run without a problem reads it
	read := mutantReads(l, b)
	var ds []detection
	for _, m := range ms {
		ds = append(ds, detection{Mutant: m, Detected: true, Unbuilt: unbuilt[m.ID], Test: by[m.ID], Read: read[m.ID]})
	}
	return ds
}

// undetected are the mutants ms as detections that no test made, each with
// what its run read.
func undetected(ms []lang.Mutant, read map[string]*lang.Reads) []detection {
	var ds []detection
	for _, m := range ms {
		ds = append(ds, detection{Mutant: m, Read: read[m.ID]})
	}
	return ds
}

// knownByFunction is byFunction of the helper's report b before the reruns
// alone (#1605), with only the functions whose mutants all have a verdict in it:
// a function with a timed-out mutant (l's PassOneStats) or an unconfirmed
// one (l's ParseUnconfirmed) is left out. Not ok if a list does not read, or
// if byFunction is not ok for either.
func knownByFunction(l lang.Language, root string, files map[string]string, funcs []string, b []byte, survivors func([]byte) ([]lang.Mutant, error)) (map[string][]detection, bool) {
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
	by, ok := byFunction(l, root, files, funcs, slices.Concat(detections(l, b), undetected(survived, mutantReads(l, b))))
	out, sure := byFunction(l, root, files, funcs, undetected(unsure, nil))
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

// byFunction groups a run's mutants ds by the function of funcs each is in,
// with files in place; not ok if one is in none of them (outside any
// function, its file unreadable).
func byFunction(l lang.Language, root string, files map[string]string, funcs []string, ds []detection) (map[string][]detection, bool) {
	by := map[string][]detection{}
	for _, f := range funcs {
		by[f] = []detection{}
	}
	for _, d := range ds {
		file := filepath.Clean(d.Mutant.File)
		src, ok := files[file]
		if !ok {
			b, _ := os.ReadFile(filepath.Join(root, file)) // unreadable: it names no function
			src = string(b)
		}
		names, _ := l.ChangedFuncs([]byte(src), map[int]bool{d.Mutant.Line: true}) // unparsable: no name
		if len(names) != 1 || by[names[0]] == nil {
			return nil, false
		}
		by[names[0]] = append(by[names[0]], d)
	}
	return by, true
}

// idLines are a package's test ids as one string, for a key.
func idLines(ids map[string]string) string {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(ids)) {
		b.WriteString(name + "=" + ids[name] + "\n")
	}
	return b.String()
}

// reachIDer is a testIDer whose ids hash only the test code each test
// reaches (#699), from the package's test files by path; not ok if one
// does not parse.
type reachIDer interface {
	ReachTestIDs(srcs map[string]string, testOnly []lang.Shape) (map[string]string, bool)
}

// packageTestIDs are the ids of the tests of package dir pkg by test name,
// with files in place, by reach where the adapter offers it, with the
// test-only packages' code in every id; nil and not ok if a test file does
// not parse.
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
