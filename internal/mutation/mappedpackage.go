package mutation

import (
	"encoding/json"
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// mappedRun is how mappedPackageIn runs a package: argv is the mutation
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

// asks is q for the answer that p keeps.
func (p place) asks(q testrun.PassOneQ) testrun.PassOneQ {
	q.View, q.Code = p.view, p.code
	return q
}

// under is how the answer of one function is kept under a key (#2069): code is
// what the key holds beside the tree and the command, tests are the values of
// answer.Tests by chosen test, and could says whether a test could call the
// function, nil for a key that holds the code of each function.
type under struct {
	code  []string
	tests map[string]string
	could func(test string) bool
}

// answerIn is the answer to q of kept that holds in the first of places, and
// how it is kept; hit says that one holds. If none does, it is the one that
// keeps the most mutants, of the narrowest key if two keep as many (#2069).
func answerIn(c runner.Config, kept testrun.KeptAnswers, places []place, q testrun.PassOneQ) (best answer, by under, hit bool) {
	var most []detection // the mutants that best keeps
	for _, p := range places {
		var found answer
		a := kept.PassOne(p.asks(q))
		if json.Unmarshal(a.Bytes, &found) != nil { // a miss has no bytes
			continue
		}
		if _, why := p.unfit(found.Mutants); why != "" { // the tests read something else now
			continue
		}
		if p.holds(found) {
			c.Emit(domainevent.DetectionMapHit{Key: p.key, Argv: q.Name(), Clone: a.Whose})
			return found, p.under, true
		}
		keeps := slices.DeleteFunc(slices.Clone(found.Mutants), func(d detection) bool { return !p.keeps(found, d) })
		if best.Mutants == nil || len(keeps) > len(most) { // an answer that keeps none still names the tests that ran
			best, by, most = found, p.under, keeps
		}
	}
	return best, by, false
}

// mappedPackageIn is pass one of the functions funcs of package pkg through
// the answers of the detection map in store, with r's runs: tree is the view
// of the production files, ids the package's test ids as the key has them. It
// gives the mutants on lines keep accepts that no test of pkg detects. A
// function's answer is keyed on r's argv for it alone, with its test selection (#1237) and no limit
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
func mappedPackageIn(l lang.Language, c runner.Config, store testrun.KeptAnswers, root, pkg string, funcs []string, ids string, mutated map[string]string, tree *testrun.View, keep func(lang.Mutant) bool, r mappedRun) ([]lang.Mutant, string) {
	asked := map[string]testrun.PassOneQ{} // once: a selecting mutator may load the coverage map for each (roborev 522)
	for _, f := range funcs {
		asked[f] = testrun.PassOneQ{Root: root, Files: mutated, Package: pkg, Function: f, IDs: ids, Run: r.argv(f)}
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
		all = withUndetected(ds, all)
	}
	tests := map[string]map[string]string{} // by function; none if a test has no id
	for _, f := range funcs {
		now, known := map[string]string(nil), true
		if r.tests != nil {
			now, known = r.tests([]string{f})
		}
		places[f] = r.places(c, pkg, f, now, answers{key: "tree", view: tree})
		var a answer
		var by under
		hit := false
		if known {
			tests[f] = now
			a, by, hit = answerIn(c, store, places[f], asked[f])
		}
		if !hit {
			c.Emit(domainevent.DetectionMapMissed{Key: places[f][0].key, Argv: asked[f].Name()}) // the hit rate's other half
			miss = append(miss, f)
			newOnly, again = spareMutants(a, r, by, sp, held, f, was, newOnly, again)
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
			return namesCatches(r, ds, miss, tests, f)
		}
		told := map[string]bool{} // by key and function, the lines that say why: the known report and the whole one store both
		put := func(by map[string][]detection) {
			for _, f := range slices.Sorted(maps.Keys(by)) { // the lines below in a fixed order
				ds := by[f]
				if _, ok := tests[f]; !ok || !sound(f, ds) {
					continue
				}
				joinEarlier(ds, was)
				ds = append(ds, held[f]...)
				keepAnswer(places, f, ds, told, c, pkg, store, asked)
			}
		}
		known := func(report []byte) {
			if by, ok := knownByFunction(l, root, mutated, miss, report, r.survivors); ok {
				put(by)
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
			put(by)
		}
		all = append(all, survived...)
	}
	if r.tests != nil {
		unnamed := countUnnamed(kept, detected)
		c.Emit(domainevent.DetectionMapAsked{Package: pkg, Kept: len(kept), Again: again, NewOnly: newOnly, Unnamed: unnamed})
	}
	left := onLines(all, keep)
	return left, ""
}

// namesCatches says whether the answer ds of function f can name the tests that
// caught its mutants: a run of miss with other tests than those of f cannot, if
// a catch has no name (#2133).
func namesCatches(r mappedRun, ds []detection, miss []string, tests map[string]map[string]string, f string) bool {
	if r.tests == nil || !slices.ContainsFunc(ds, detection.unnamed) {
		return true
	}
	chosen, _ := r.tests(miss) // one without an id: nil, which no function with a catch chose
	return maps.Equal(chosen, tests[f])
}

// withUndetected is all and the mutants of ds that no test detects.
func withUndetected(ds []detection, all []lang.Mutant) []lang.Mutant {
	for _, d := range ds {
		if !d.Detected {
			all = append(all, d.Mutant)
		}
	}
	return all
}

// keepAnswer stores the answer ds of function f under each of its places that
// it fits, down to the narrowest key that is not of the functions (#2069). Why
// it does not fit a key is told once (#2068).
func keepAnswer(places map[string][]place, f string, ds []detection, told map[string]bool, c runner.Config, pkg string, store testrun.KeptAnswers, asked map[string]testrun.PassOneQ) {
	for _, p := range places[f] { // the last is the tree: every answer fits
		if id, why := p.unfit(ds); why != "" {
			if !told[p.key+" "+f] {
				told[p.key+" "+f] = true
				c.Emit(domainevent.DetectionMapKeyNotUsed{Key: p.key, Package: pkg, Function: f, Mutant: id, Why: why})
			}
			continue
		}
		b, _ := json.Marshal(answer{p.tests, ds}) // strings, ints and bools: no error
		store.KeepPassOne(p.asks(asked[f]), b)
		if p.of == nil { // the narrowest key that is not of the functions (#2069)
			break
		}
	}
}

// spareMutants sorts the mutants of a, the answer of function f that does not
// hold (#2135): one that it keeps goes to sp.kept and held, an undetected one to
// sp.only and was, for the new tests only. It counts on newOnly and again.
func spareMutants(a answer, r mappedRun, by under, sp spared, held map[string][]detection, f string, was map[string]*lang.Reads, newOnly int, again int) (int, int) {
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
	return newOnly, again
}

// joinEarlier adds to each mutant of ds what its earlier runs read (#2068).
func joinEarlier(ds []detection, was map[string]*lang.Reads) {
	for i, d := range ds {
		if earlier, ok := was[d.Mutant.ID]; ok {
			ds[i].Read = joined(earlier, d.Read)
		}
	}
}

// countUnnamed is how many mutants a test caught that has no name (#2133).
func countUnnamed(kept []detection, detected []detection) int {
	unnamed := 0
	for _, d := range slices.Concat(kept, detected) {
		if d.unnamed() {
			unnamed++
		}
	}
	return unnamed
}

// onLines is the mutants of all on lines that keep accepts.
func onLines(all []lang.Mutant, keep func(lang.Mutant) bool) []lang.Mutant {
	var left []lang.Mutant
	for _, m := range all {
		if keep(m) {
			left = append(left, m)
		}
	}
	return left
}
