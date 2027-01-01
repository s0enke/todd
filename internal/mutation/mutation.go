package mutation

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/semaphore"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// List are the mutants of package pkg in a shadow copy of root (with
// files set), only of the functions funcs unless nil; no test runs (#223).
func List(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, pkg string, funcs []string) ([]lang.Mutant, string) {
	ls := listing{l}
	set, problem := setOf(vcs, l, func([]string) lang.Language {
		return ls
	}, c, l.ParseMutation, root, pkg, files, funcs)
	return slices.Collect(maps.Keys(set)), problem
}

// Caught says for each mutant whether one of the units chosen for it fails
// with the mutant applied in a shadow copy of root (with files set) (Q71).
// A run stops at twice the unmutated run of all those units plus 10 s
// (#335; Q56 times only the test binary, these runs build it too): a
// mutant that hangs times out, which counts as caught.
//
// It sends each mutant through the pass-one runs of the test packages its
// units are in, against its tests of that package, the cheapest package first,
// until one catches it (#238), when l is a
// lang.PassOner and c.PassOne is on (#1148, #1739). packages maps
// a unit's package to its dir, as a coverage map's Packages does; a nil map
// runs every mutant alone.
//
// units must have the facts of a coverage map of root with files set. Where
// each of them passed there, with a time and a CPU time, pass one starts
// without the timing run (that unmutated run), at limits from those times, and
// the timing run follows only if a mutant is left for a run of its own (#2058).
func Caught(vcs vcs.VCS, l lang.Language, c runner.Config, packages map[string]string, root string, files map[string]string, mutants []lang.Mutant, units func(lang.Mutant) []lang.Unit) ([]bool, string) {
	return caughtIn(vcs, l, c, packages, root, files, mutants, units, nil, nil)
}

// CaughtCounted is Caught with how many mutants pass one settled, and how
// many of the other mutants took their run's outcome from the store
// (#1739), so no run followed either.
func CaughtCounted(vcs vcs.VCS, l lang.Language, c runner.Config, packages map[string]string, root string, files map[string]string, mutants []lang.Mutant, units func(lang.Mutant) []lang.Unit) ([]bool, int, int, string) {
	return caughtCountedIn(vcs, l, c, packages, root, files, mutants, units, nil, nil)
}

// caughtIn is Caught with an optional per-unit-set limit cache. A
// confirmation (Confirming) runs the lost one at a time (lost.FirstConfirmed),
// so a cache lets it time each unit set once and reuse that limit instead of
// timing the same set for every mutant (#549). A nil cache times every call,
// as a plain Caught does.
func caughtIn(vcs vcs.VCS, l lang.Language, c runner.Config, packages map[string]string, root string, files map[string]string, mutants []lang.Mutant, units func(lang.Mutant) []lang.Unit, timed map[string]time.Duration, mu *sync.Mutex) ([]bool, string) {
	out, _, _, problem := caughtCountedIn(vcs, l, c, packages, root, files, mutants, units, timed, mu)
	return out, problem
}

// caughtCountedIn is caughtIn with how many mutants pass one settled, and how
// many of the others took their outcome from the store.
func caughtCountedIn(vcs vcs.VCS, l lang.Language, c runner.Config, packages map[string]string, root string, files map[string]string, mutants []lang.Mutant, units func(lang.Mutant) []lang.Unit, timed map[string]time.Duration, mu *sync.Mutex) ([]bool, int, int, string) {
	out := make([]bool, len(mutants))
	if len(mutants) == 0 {
		return out, 0, 0, ""
	}
	var all []lang.Unit
	seen := map[lang.UnitID]bool{}
	for _, m := range mutants {
		for _, u := range units(m) {
			if k := (lang.UnitID{u.Package, u.Test}); !seen[k] {
				seen[k] = true
				all = append(all, u)
			}
		}
	}
	unmutated := c        // the timing run's config: it runs every test
	c.FirstFailure = true // the mutants' runs only ask whether any test fails (Q80)
	po, ok := l.(lang.PassOner)
	ok = ok && c.PassOne && packages != nil
	// The map says each test passed, and how long it took: pass one needs no timing run (#2058).
	mapped := !c.Confirm && !slices.ContainsFunc(all, func(u lang.Unit) bool { return u.Failed || u.Elapsed == 0 || u.CPU == 0 })
	green := mapped
	limitOf := func(us []lang.Unit) time.Duration { return runner.UnitsLimit(runner.Config{}, us).UnitTimeout }
	if !mapped {
		c.TestTimeout, green = confirmLimit(vcs, l, unmutated, root, files, all, timed, mu)
		limitOf = func([]lang.Unit) time.Duration { return c.TestTimeout }
	}
	done, inStore := make([]bool, len(mutants)), make([]bool, len(mutants))
	if ok && green { // a timing run that is not green leaves each mutant to its own run (#1205)
		passOneCaught(vcs, l, po, c, limitOf, packages, root, files, mutants, units, out, done, inStore)
	}
	settled, open := 0, false // open: a mutant needs its own run of tests
	for i, d := range done {
		us := units(mutants[i])
		none := us != nil && len(us) == 0 // no test to run; nil runs them all
		if d {
			settled++
		} else if !none && (!inStore[i] || c.Outcomes.Root != root) { // another root's store answers no own run (#1295)
			open = true
		}
	}
	if mapped && open { // an own run keeps the limit of a timing run (Q136)
		c.TestTimeout, _ = confirmLimit(vcs, l, unmutated, root, files, all, timed, mu)
	}
	problems := make([]string, len(mutants))
	hit := make([]bool, len(mutants))
	limit := runtime.GOMAXPROCS(0)
	runner.Parallel(len(mutants), limit, func(i int) {
		if done[i] {
			return
		}
		m := mutants[i]
		set := map[string]string{}
		maps.Copy(set, files)
		mutated, problem := applied(root, files, m)
		if problem != "" {
			problems[i] = problem
			return
		}
		set[filepath.Clean(m.File)] = mutated
		var r lang.Result
		r, hit[i] = mutantResultHit(vcs, problems, i, l, c, root, set, units, m)
		out[i] = r != lang.Green
	})
	stored := 0
	for _, h := range hit {
		if h {
			stored++
		}
	}
	for _, problem := range problems {
		if problem != "" {
			return nil, settled, stored, problem
		}
	}
	return out, settled, stored, ""
}

// passOneCaught decides through pass one each mutant that has units,
// whatever package its file is in (#1148): one helper run per test package,
// each mutant against its own tests of that package at limitOf the run's
// units, and at the CPU limit of their CPU times in the map (#1439). A package with
// a unit that has no CPU time gets no helper run, also when only a caught
// mutant has that unit: its mutants go to their own
// runs, as after a failed one (#1791). A mutant whose
// units span test packages joins the run of each (#1739), until one catches it. A mutant one
// report names as killed is caught and done; one that every report of its
// runs names as survived is not caught, and done. A run that fails, or a
// mutant a report does not name, leaves it to its own run, as is a mutant
// whose run the outcome store has (#1739), which stored then says. A run cut off at
// TODD_MUTATION_TIMEOUT settles the mutants its helper named before the cut,
// and is never stored (#1732). Core
// applies each mutant's diff and sends the mutated files in the run (#1137); a
// mutant whose diff does not apply is left to its own run, which reports it.
// A run that reads logs the helper's stats as SetBy does (#1169), and a mutant
// its type check removed does not compile, so it is caught and done.
// caughtCountedIn calls it only when the coverage map or a green timing run
// says that the mutants' units pass, as the helper
// does not run the tests of the run unmutated (#1205, #1904, #2058). A run's report goes
// through the outcome store of the check's own root, keyed by caughtCommand:
// a stored one runs no helper, and a report is stored once it reads with no
// open timeout (#1096, Q74). The key is of the package's whole group, also of
// the mutants whose own run is stored, so an own run stored since the report
// does not change it (#1758); the helper runs only the others.
//
// The packages run in the order of their cost, set once before the first run,
// the cheapest first: the sum of the CPU times of their units. A mutant that one package's report
// names killed or removed goes to no later package, and a package with no
// mutant left gets no helper run (#238). The key's whole group holds the
// caught mutants too.
func passOneCaught(vcs vcs.VCS, l lang.Language, po lang.PassOner, c runner.Config, limitOf func([]lang.Unit) time.Duration, packages map[string]string, root string, files map[string]string, mutants []lang.Mutant, units func(lang.Mutant) []lang.Unit, out, done, stored []bool) {
	groups := map[string][]int{}
	srcs := make([]string, len(mutants))
	runs, survivedIn := make([]int, len(mutants)), make([]int, len(mutants)) // a mutant's runs, and those whose report names it survived
	for i, m := range mutants {
		us := units(m)
		var problem string
		srcs[i], problem = applied(root, files, m)
		if problem != "" {
			continue
		}
		stored[i] = storedRun(vcs, l, c, files, m, srcs[i], us)
		for _, u := range us {
			if dir := packages[u.Package]; !slices.Contains(groups[dir], i) {
				groups[dir] = append(groups[dir], i)
				runs[i]++
			}
		}
	}
	timed := func(dir string) []lang.Unit {
		return groupUnits(groups, dir, stored, units, mutants, packages)
	}
	for _, dir := range cheapestFirst(groups, timed) {
		is, whole, run := groupRuns(limitOf, timed, dir, groups, units, mutants, packages, stored, done, srcs)
		if len(is) == 0 {
			continue // each mutant's own run is stored (#1739) or an earlier package caught it (#238): no helper run
		}
		run.CPULimit = runner.CPULimit(timed(dir)) // the map's CPU times of its units (#1439)
		if run.CPULimit == 0 {
			c.Emit(domainevent.PassOneCaught{Package: dir, Mutants: len(is), Killed: 0, Survived: 0, Removed: 0, Fallback: len(is), Problem: "a test has no CPU time in the map"})
			continue // no helper run without a CPU limit (#1791)
		}
		tests := map[string][]string{}
		for _, m := range whole.Mutants {
			tests[m.Mutant.ID] = m.Tests
		}
		r := runner.Reports(vcs, c, func(testrun.ReportQ) testrun.ReportA {
			start := time.Now()
			b, problem := reportCut(vcs, l, po.PassOneFor(run), c, root, dir, files, nil) // a failed run names none; a cut one, the verdicts it had (#1732)
			if problem == "" {
				logPassOneStats(po, b, c, dir, time.Since(start).Milliseconds())
			}
			return testrun.ReportA{{Bytes: b, Problem: problem}}
		}).Report(testrun.ReportQ{
			Root:  root,
			Files: files,
			Runs:  []testrun.MutationRun{testrun.CaughtRun{Fingerprint: po.PassOneFingerprint(), Package: dir, Tests: tests}},
			Keep:  func(b []byte) bool { return !unconfirmedIn(l, b) }, // only a report with no open timeout (Q74, #1096)
		})[0]
		b, problem, removed := r.Bytes, r.Problem, po.PassOneStats(r.Bytes).TypeCheckRemovedMutants
		killed, _ := l.ParseMutation(b)
		survived, _ := l.ParseSurvivors(b)
		named := map[bool]int{} // by killed
		nRemoved := 0
		for _, i := range is {
			if slices.ContainsFunc(removed, func(r lang.PassOneRemoved) bool { return r.ID == mutants[i].ID }) {
				out[i], done[i] = true, true
				nRemoved++
				continue
			}
			isM := func(x lang.Mutant) bool { return x.ID == mutants[i].ID }
			switch {
			case slices.ContainsFunc(killed, isM):
				out[i], done[i] = true, true
				named[true]++
			case slices.ContainsFunc(survived, isM):
				survivedIn[i]++
				named[false]++
			}
		}
		c.Emit(domainevent.PassOneCaught{Package: dir, Mutants: len(is), Killed: named[true], Survived: named[false], Removed: nRemoved, Fallback: len(is) - named[true] - named[false] - nRemoved, Problem: problem})
	}
	for i := range mutants {
		if runs[i] > 0 && survivedIn[i] == runs[i] {
			done[i] = true // every run names it survived: not caught
		}
	}
}

// groupUnits are the units of dir's group without the stored, each once. The
// caught count too, so no limit depends on what an earlier package caught
// (#238).
func groupUnits(groups map[string][]int, dir string, stored []bool, units func(lang.Mutant) []lang.Unit, mutants []lang.Mutant, packages map[string]string) []lang.Unit {
	var us []lang.Unit
	seen := map[lang.UnitID]bool{}
	for _, i := range groups[dir] {
		if stored[i] {
			continue
		}
		for _, u := range units(mutants[i]) {
			if k := (lang.UnitID{u.Package, u.Test}); packages[u.Package] == dir && !seen[k] {
				seen[k] = true
				us = append(us, u)
			}
		}
	}
	return us
}

// groupRuns are the two runs of package dir in passOneCaught: whole, the
// group's, which keys its report, and run, the helper's, without the stored
// and the caught, which is still without its CPU limit. is are the indices of
// run's mutants.
func groupRuns(limitOf func([]lang.Unit) time.Duration, timed func(dir string) []lang.Unit, dir string, groups map[string][]int, units func(lang.Mutant) []lang.Unit, mutants []lang.Mutant, packages map[string]string, stored []bool, done []bool, srcs []string) ([]int, lang.PassOneRun, lang.PassOneRun) {
	var is []int              // the group without the stored and the caught: the helper's run
	var whole lang.PassOneRun // the group with them: the report's key
	run := lang.PassOneRun{Limit: limitOf(timed(dir)), Mutated: map[string]string{}}
	for _, i := range groups[dir] {
		var tests []string
		for _, u := range units(mutants[i]) {
			if packages[u.Package] == dir {
				tests = append(tests, u.Test)
			}
		}
		m := lang.PassOneMutant{Mutant: mutants[i], Tests: tests}
		whole.Mutants = append(whole.Mutants, m)
		if stored[i] || done[i] {
			continue
		}
		is = append(is, i)
		run.Mutated[mutants[i].ID] = srcs[i]
		run.Mutants = append(run.Mutants, m)
	}
	return is, whole, run
}

// caughtReport is the report of run over package dir, with why it was cut or
// failed and the mutants its type check removed: the stored one of command, or
// that of a helper run, which it stores.
func caughtReport(oc *outcomes.Check, files map[string]string, command outcomes.Command, c runner.Config, dir string, po lang.PassOner, vcs vcs.VCS, l lang.Language, run lang.PassOneRun, root string) ([]byte, string, []lang.PassOneRemoved) {
	b, whose, hit := oc.ReportFrom(files, command)
	var problem string
	var removed []lang.PassOneRemoved
	if hit {
		c.Emit(domainevent.StoreHitOfPackage{Store: "pass one caught", Package: dir, Clone: whose})
		removed = po.PassOneStats(b).TypeCheckRemovedMutants
	} else {
		start := time.Now()
		b, problem = reportCut(vcs, l, po.PassOneFor(run), c, root, dir, files, nil) // a failed run names none; a cut one, the verdicts it had (#1732)
		if problem == "" {
			removed = logPassOneStats(po, b, c, dir, time.Since(start).Milliseconds()).TypeCheckRemovedMutants
			if !unconfirmedIn(l, b) {
				oc.PutReport(files, command, b) // only a report with no open timeout (Q74, #1096)
			}
		} else {
			removed = po.PassOneStats(b).TypeCheckRemovedMutants // never stored
		}
	}
	return b, problem, removed
}

// storedRun says whether the outcome store has the run of mutant m, from
// source src, against us, as MutantResult looks it up: its own run then
// takes the stored outcome and needs no helper run (#1739). A hit that
// MutantResult would not take (a confirmation run, another root's store)
// sends the mutant to an own run in place of pass one and changes no
// verdict: that run decides it.
func storedRun(vcs vcs.VCS, l lang.Language, c runner.Config, files map[string]string, m lang.Mutant, src string, us []lang.Unit) bool {
	set := map[string]string{}
	maps.Copy(set, files)
	set[filepath.Clean(m.File)] = src
	_, ok := c.Outcomes.Start(vcs, c).Get(set, runner.UnitsOutcomeCommand(l, c, us))
	return ok
}

// caughtCommand is the store key of Caught's pass-one run of package dir
// (#1096): the helper's fingerprint and each mutant's id with its tests.
// It holds no limit: that comes anew in each check, from the map or a timing
// run (#1743, #2058).
// Nor does it hold an order: the mutants by id, each one's tests sorted, as
// the callers take both from maps.
func caughtCommand(po lang.PassOner, dir string, run lang.PassOneRun) outcomes.Command {
	argv := []string{"pass-one caught", po.PassOneFingerprint(), dir}
	ms := slices.Clone(run.Mutants)
	slices.SortFunc(ms, func(a, b lang.PassOneMutant) int { return strings.Compare(a.Mutant.ID, b.Mutant.ID) })
	for _, m := range ms {
		argv = append(argv, m.Mutant.ID, strings.Join(slices.Sorted(slices.Values(m.Tests)), " "))
	}
	return func(func([]lang.Unit) time.Duration) []string { return argv }
}

// unconfirmedIn says whether report b of l names a mutant whose run told
// nothing, an open timeout (#754): such a report is not stored (#1096).
func unconfirmedIn(l lang.Language, b []byte) bool {
	u, ok := l.(lang.Unconfirmer)
	if !ok {
		return false
	}
	ms, _ := u.ParseUnconfirmed(b) // unreadable: it names none
	return len(ms) > 0
}

// confirmLimit times the unmutated run of all, past the outcome store
// (#1547), and returns twice it plus 10 s
// (#335), the limit a mutant's run stops at, and whether that run was green
// (#1205). With a cache it times a unit set once and reuses that limit (#549);
// the mutex guards the map, which several callers may reach. A cached limit
// reports not green.
func confirmLimit(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, all []lang.Unit, timed map[string]time.Duration, mu *sync.Mutex) (time.Duration, bool) {
	var key string
	if mu != nil {
		key = fmt.Sprintf("%v", all)
		mu.Lock()
		d, ok := timed[key]
		mu.Unlock()
		if ok {
			return d, false
		}
	}
	start := time.Now()
	a := runner.UnitsRun(vcs, l, c, testrun.UnitsQ{Root: root, Files: files, Units: all, Timed: true}) // a problem shows again in the mutants' runs
	d := runner.Limit(time.Since(start))
	if mu != nil {
		mu.Lock()
		timed[key] = d
		mu.Unlock()
	}
	return d, a.Result == lang.Green
}

// Confirming is Caught as a confirmation run (Q89, #549), for
// lost.FirstConfirmed: alone, past the outcome store, timing each unit set
// once across the one-at-a-time runs.
func Confirming(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string) func([]lang.Mutant, func(lang.Mutant) []lang.Unit) ([]bool, string) {
	c.Confirm = true
	timed := map[string]time.Duration{}
	var mu sync.Mutex
	return func(ms []lang.Mutant, units func(lang.Mutant) []lang.Unit) ([]bool, string) {
		return caughtIn(vcs, l, c, nil, root, files, ms, units, timed, &mu)
	}
}

// UnitOf is the unit that detected each mutant in by (DetectedBy's), as
// a run takes it; none if it can't be told, so lost.FirstConfirmed keeps the
// catch.
func UnitOf(by map[lang.Mutant]lang.UnitID) func(lang.Mutant) []lang.Unit {
	return func(m lang.Mutant) []lang.Unit {
		u, ok := by[m]
		if !ok {
			return nil
		}
		return []lang.Unit{{Package: u[0], Test: u[1]}}
	}
}

// SetBy is the mutants parse reads from the report of the mutation run on
// the production files of package pkg in a shadow copy of root (with files
// set) for l; only the functions funcs unless nil. The run is s's choice
// of tests for it (#1362): its argv, and the pass-one helper's tests, limit
// and map, come from For's Choice. A language that cannot run only some
// tests runs its own run. For a lang.Resolver the functions split across
// up to GOMAXPROCS runs at once (#754): a load timeout there only costs a
// rerun alone, it never fakes a kill (Q106); the reruns start once every
// run ended. Each run's report goes through the check's outcome cache: a
// call stored before does not run again; a call is stored only once its
// report reads, so a timeout, a failure or an unreadable report runs again
// (#350, Q74).
func SetBy(broker runner.MapsBroker, vcs vcs.VCS, l lang.Language, s Selection, c runner.Config, parse func([]byte) ([]lang.Mutant, error), root, pkg string, files map[string]string, funcs []string) (map[lang.Mutant]bool, string) {
	return setByAsking(nil, broker.For(vcs, l, c), vcs, l, s, c, parse, root, pkg, files, funcs)
}

// setByAsking is SetBy with maps, the test run port that a pass-one helper's
// run asks for the unmutated results of its tests (#1789, #1790), and known,
// which takes that run's report (helperRun; nil: nobody asks for it).
func setByAsking(known func(report []byte), maps testrun.Maps, vcs vcs.VCS, l lang.Language, s Selection, c runner.Config, parse func([]byte) ([]lang.Mutant, error), root, pkg string, files map[string]string, funcs []string) (map[lang.Mutant]bool, string) {
	return setBySparing(spared{}, known, maps, vcs, l, s, c, parse, root, pkg, files, funcs)
}

// setBySparing is setByAsking without what sp spares the pass-one helper's
// run (#2135). The wrapper's run is whole: it judges the mutants of sp too.
func setBySparing(sp spared, known func(report []byte), maps testrun.Maps, vcs vcs.VCS, l lang.Language, s Selection, c runner.Config, parse func([]byte) ([]lang.Mutant, error), root, pkg string, files map[string]string, funcs []string) (map[lang.Mutant]bool, string) {
	_, selects := s.l.(lang.TestsMutator)
	choice := func(funcs []string) Choice {
		if !selects {
			return Choice{}
		}
		return s.For(pkg, funcs)
	}
	mutatorFor := func(funcs []string) lang.Language { return s.run(pkg, funcs) }
	plan := func() helperRun {
		h := helperRun{listing: s.listing(l), known: known, spared: sp}
		ch := choice(funcs)
		if ch.Tests != nil {
			h.tests, h.limit, h.cpu, h.selected, h.cov = ch.Tests, ch.Limit, ch.CPULimit, true, s.plannedMap()
		}
		h.answer = func() (unmutated, string, string) {
			if s.noMap != "" { // a question repeats the coverage run that failed
				return unmutated{}, "no map: " + s.noMap, ""
			}
			tree := cycle.Undiffed(files)
			plain := func(units []lang.Unit) (lang.Result, string) {
				r, _, problem := runner.UnitsResult(vcs, l, c, root, tree, units)
				return r, problem
			}
			return answered(plain, maps, l, root, tree, pkg, ch.Tests)
		}
		return h
	}
	slices.Sort(funcs) // the same call, the same command (#347)
	var why string
	if po, ok := l.(lang.PassOner); ok && c.PassOne {
		set, w, problem := setByHelper(vcs, l, po, mutatorFor(funcs), plan(), c, parse, root, pkg, files, funcs)
		if w == "" {
			return set, problem
		}
		why = w
	}
	return setByWrapper(vcs, l, mutatorFor, why, c, parse, root, pkg, files, funcs)
}

// run is s's language for the mutation run of package pkg's functions
// funcs: For's choice of its tests, or s's own run of every test where its
// language runs only all or For chooses the whole package (#1362).
func (s Selection) run(pkg string, funcs []string) lang.Language {
	t, selects := s.l.(lang.TestsMutator)
	if !selects {
		return s.l
	}
	ch := s.For(pkg, funcs)
	if ch.Tests == nil { // the whole package, every test: For logged why
		return s.l
	}
	return running{Language: s.l, t: t, tests: ch.Tests, limit: ch.Limit}
}

// helperRun is what the pass-one helper runs (#1102): the mutator whose
// report lists exactly the run's mutants, and for a run of some tests
// (selected) those tests, their limit and the map they came from (#1094).
type helperRun struct {
	listing  lang.Language
	tests    []string
	limit    time.Duration
	cpu      time.Duration // the CPU limit beside limit (#1439); zero: none of its own
	selected bool
	cov      lang.CoverageMap

	// answer is what the test run port's answer says of the run's tests, as
	// answered gives it (#1790).
	answer func() (un unmutated, why, problem string)

	unmutated unmutated // a selected run takes the longer of its own limits and these (#1903)

	// known takes the helper's report as it read, once, before the reruns
	// alone of its timed-out and unconfirmed mutants: they may wait for the
	// package slots and be cut off (#2141). A report with no such mutant is
	// not given: the run ends at once. nil: nobody asks for it.
	known func(report []byte)

	spared spared // what stored answers spare the run (#2135)
}

// unmutated is what a mutant run knows of its tests with no mutant in place
// (#1788), once they ran and passed: limit, each mutant's time limit by
// Q84's rule of their time. The test run port's answer fills it for the
// pass-one helper (#1790), the prepare run for the wrapper (#1791); without
// either, it is zero and the wrapper checks and times the tests itself.
type unmutated struct {
	limit time.Duration
	cpu   time.Duration // the helper run's CPU limit by the same rule (#1789); zero for the wrapper
}

// setByHelper is setByAsking by po's pass-one helper's run of pl, mutator's
// mutants and tests (#1090): a mutator that wraps l, diff mode (#361) or test
// selection (#497), restricts both, and pl holds the restricted listing and
// the selection (#1102). The helper is one run of the whole package, so one
// store key (#1099), and a stored report needs no answer. The helper runs
// only with an answer that gives both limits, which it does only when each
// test passed; else why says why
// not, and the run is the wrapper's (#1791).
func setByHelper(vcs vcs.VCS, l lang.Language, po lang.PassOner, mutator lang.Language, pl helperRun, c runner.Config, parse func([]byte) ([]lang.Mutant, error), root, pkg string, files map[string]string, funcs []string) (set map[lang.Mutant]bool, why, problem string) {
	parse = once(parse)
	logRun := func(stored int, path string) {
		c.Emit(domainevent.PassOneRunPlanned{Package: pkg, Shards: 1, Stored: stored, Whole: funcs == nil, Path: path})
	}
	run := func(testrun.ReportQ) testrun.ReportA {
		var r testrun.Report
		if pl.unmutated, why, r.Problem = pl.answer(); why != "" || r.Problem != "" {
			return testrun.ReportA{r}
		}
		var listingBytes []byte
		if p, ok := l.(lang.Partitioner); ok {
			if listingBytes, _, r.Problem = partsOf(vcs, l, pl.listing, p, c, root, pkg, files, funcs, 1); r.Problem != "" {
				return testrun.ReportA{r}
			}
		}
		logRun(0, "helper")
		_, r.Bytes, r.Problem = helperSet(vcs, l, po, mutator, c, parse, root, pkg, files, funcs, listingBytes, pl)
		return testrun.ReportA{r}
	}
	argv, _ := keyed(mutator).Mutation(pkg, funcs)
	r := runner.Reports(vcs, c, run).Report(testrun.ReportQ{
		Root:  root,
		Files: files,
		Runs:  []testrun.MutationRun{testrun.HelperRun{Argv: argv, Fingerprint: po.PassOneFingerprint(), Planned: pl.cov.Units != nil, Kept: pl.spared.kept, Only: pl.spared.only}},
		Keep:  readBy(parse),
	})[0]
	if why != "" || r.Problem != "" || r.Bytes == nil { // no bytes: no mutant was left to run (#2135)
		return nil, why, r.Problem
	}
	if set, problem = Parse(parse, r.Bytes); problem != "" {
		return nil, "", problem
	}
	if r.Stored {
		logRun(1, "wrapper")
	}
	return set, "", ""
}

// setOf is setByWrapper of a run that asked no port.
func setOf(vcs vcs.VCS, l lang.Language, mutatorFor func(funcs []string) lang.Language, c runner.Config, parse func([]byte) ([]lang.Mutant, error), root, pkg string, files map[string]string, funcs []string) (map[lang.Mutant]bool, string) {
	slices.Sort(funcs) // the same call, the same command (#347)
	return setByWrapper(vcs, l, mutatorFor, "", c, parse, root, pkg, files, funcs)
}

// once is parse that reads each report one time and then gives the same answer
// (#1596): the rule of what is stored (readBy) reads a report before the caller
// does, and the parse of the detection map records what it reads.
func once(parse func([]byte) ([]lang.Mutant, error)) func([]byte) ([]lang.Mutant, error) {
	type answer struct {
		mutants []lang.Mutant
		err     error
	}
	read := map[string]answer{}
	return func(b []byte) ([]lang.Mutant, error) {
		a, ok := read[string(b)]
		if !ok {
			a.mutants, a.err = parse(b)
			read[string(b)] = a
		}
		return a.mutants, a.err
	}
}

// setByWrapper is setByAsking by the mutation tool's own runs, with
// mutatorFor's mutator for a run of some of the sorted funcs (#1362). why is
// why the pass-one helper did not run, for the pass 1 run line (#1791);
// empty: the run was not eligible.
func setByWrapper(vcs vcs.VCS, l lang.Language, mutatorFor func(funcs []string) lang.Language, why string, c runner.Config, parse func([]byte) ([]lang.Mutant, error), root, pkg string, files map[string]string, funcs []string) (map[lang.Mutant]bool, string) {
	parse = once(parse)
	procs := runtime.GOMAXPROCS(0)
	if _, ok := l.(lang.Resolver); !ok {
		procs = 1 // one run: a timeout under load would count as a kill (Q106)
	}
	shards := shardsOf(funcs, procs)
	p, parted := l.(lang.Partitioner)
	path := "wrapper"
	if _, listed := mutatorFor(funcs).(listing); listed {
		path, parted, shards = "listing", false, [][]string{funcs} // one run: it runs no test
	}
	parts := 0
	if parted {
		parts, shards = procs, slices.Repeat([][]string{funcs}, procs) // the package or its functions, in parts (#980, #1042)
	}
	runs, reports := make([]testrun.MutationRun, len(shards)), make([]string, len(shards))
	for i, funcs := range shards {
		argv, report := mutatorFor(funcs).Mutation(pkg, funcs)
		runs[i], reports[i] = testrun.ToolRun{Argv: argv, Part: i, Parts: parts}, report
	}
	logRun := func(left int, preamble []any) {
		if why != "" {
			preamble = append(preamble, "preamble why", why)
		}
		c.LogLine("pass 1 run", append([]any{"package", pkg, "shards", len(shards), "stored", len(shards) - left, "whole", funcs == nil, "path", path}, preamble...)...)
	}
	ran := false
	run := func(q testrun.ReportQ) testrun.ReportA {
		ran = true
		a, left := make(testrun.ReportA, len(q.Runs)), make([]int, len(q.Runs))
		for j, r := range q.Runs {
			left[j] = r.(testrun.ToolRun).Part
		}
		var skips []map[string]string
		if parted { // the listing splits them
			if _, skips, a[0].Problem = partsOf(vcs, l, listing{l}, p, c, root, pkg, files, funcs, parts); a[0].Problem != "" {
				return a
			}
		}
		un, preamble, problem := preambled(vcs, l, mutatorFor, c, root, pkg, files, shards, left)
		if problem != "" {
			a[0].Problem = problem
			return a
		}
		logRun(len(left), preamble)
		runner.Parallel(len(left), len(left), func(j int) {
			i := left[j]
			argv := slices.Clone(q.Runs[j].(testrun.ToolRun).Argv)
			in := map[string]string{}
			maps.Copy(in, files)
			if parted {
				argv = p.Part(argv)
				maps.Copy(in, skips[i])
			}
			a[j].Bytes, a[j].Problem = Report(vcs, l, rerunning{mutatorFor(shards[i]), planned(l, argv, lang.MutationRun{Limit: un.limit}), reports[i]}, c, root, pkg, in, shards[i])
		})
		for j, i := range left {
			_, a[j].Bytes, a[j].Problem = shardRead(vcs, l, mutatorFor(shards[i]), c, parse, root, pkg, files, shards[i], un, a[j].Bytes, a[j].Problem)
			if a[j].Problem != "" {
				clear(a[j+1:]) // the package has its problem: no rerun for the others
				break
			}
		}
		return a
	}
	set := map[lang.Mutant]bool{}
	for _, r := range runner.Reports(vcs, c, run).Report(testrun.ReportQ{Root: root, Files: files, Runs: runs, Keep: readBy(parse)}) {
		if r.Problem != "" {
			return nil, r.Problem
		}
		if r.Bytes == nil {
			continue // it did not start: another one has the problem
		}
		more, problem := Parse(parse, r.Bytes)
		if problem != "" {
			return nil, problem
		}
		maps.Copy(set, more)
	}
	if !ran {
		logRun(0, nil)
	}
	return set, ""
}

// shardRead reads report b of m's run of funcs, or its problem, into a set
// once resolved, with the resolved report (#974).
func shardRead(vcs vcs.VCS, l, m lang.Language, c runner.Config, parse func([]byte) ([]lang.Mutant, error), root, pkg string, files map[string]string, funcs []string, un unmutated, b []byte, problem string) (map[lang.Mutant]bool, []byte, string) {
	if problem == "" {
		logPassOne(l, m, c, b)
		b, problem = resolvedWith(vcs, l, m, c, root, pkg, files, funcs, b, un, nil)
	}
	if problem != "" {
		return nil, nil, problem
	}
	set, problem := Parse(parse, b)
	return set, b, problem
}

// storedSet reads the stored report of each of n shards, keyed by command,
// into set; run is the shards with none stored.
func storedSet(oc *outcomes.Check, c runner.Config, parse func([]byte) ([]lang.Mutant, error), files map[string]string, command func(i int) outcomes.Command, n int) (set map[lang.Mutant]bool, run []int, problem string) {
	set = map[lang.Mutant]bool{}
	for i := range n {
		more, ok, problem := storedReport(oc, c, parse, files, command(i))
		if !ok {
			run = append(run, i)
			continue
		}
		if problem != "" {
			return nil, nil, problem
		}
		maps.Copy(set, more)
	}
	return set, run, ""
}

// storedReport reads the stored report of the run command into set; stored
// says whether there is one.
func storedReport(oc *outcomes.Check, c runner.Config, parse func([]byte) ([]lang.Mutant, error), files map[string]string, command outcomes.Command) (set map[lang.Mutant]bool, stored bool, problem string) {
	b, whose, ok := oc.ReportFrom(files, command)
	if !ok {
		return nil, false, ""
	}
	c.Emit(domainevent.StoreHitOfRun{Store: "report", Argv: command(nil), Clone: whose})
	set, problem = Parse(parse, b)
	return set, true, problem
}

// partsOf is listingMut's listing of funcs, split by p into n parts. The
// listing is the mutator's restricted one (its whole package, or a diff
// run's changed lines): in diff mode it lists every mutant of funcs, more
// than the run, so an extra checksum only skips a mutant the run would not
// run anyway (#1042, #1102).
func partsOf(vcs vcs.VCS, l, listingMut lang.Language, p lang.Partitioner, c runner.Config, root, pkg string, files map[string]string, funcs []string, n int) (listingBytes []byte, parts []map[string]string, problem string) {
	listingBytes, problem = Report(vcs, l, listingMut, c, root, pkg, files, funcs)
	if problem != "" {
		return nil, nil, problem
	}
	parts, err := p.Parts(listingBytes, n)
	if err != nil {
		return nil, nil, "todd could not read the mutation listing (" + err.Error() + ")"
	}
	return listingBytes, parts, ""
}

// helperArgv is the pass-one helper's store key for mutator's run of funcs.
// The mutator's own argv carries pkg and funcs and tells a plain run from a
// diff-mode / test-selecting one (#1102), so they do not collide; the
// suffix keeps the helper's report apart from the wrapper's and, with the
// fingerprint, from an older helper's (#1099). It holds the run's test
// selection, not its limit (#1743).
func helperArgv(mutator lang.Language, po lang.PassOner, cov lang.CoverageMap, pkg string, funcs []string) []string {
	argv, _ := keyed(mutator).Mutation(pkg, funcs)
	suffix := "pass-one helper"
	suffix += " " + po.PassOneFingerprint()
	// A planned run's report is apart from a listing run's (#1094).
	if cov.Units != nil {
		suffix += " planned"
	}
	return append(argv, suffix)
}

// helperSet runs the pass-one helper's run of pl over funcs, mutator's
// mutants, and reads its report b into set (#1090). If pl.spared leaves no
// mutant, the helper does not start and b is nil (#2135).
func helperSet(vcs vcs.VCS, l lang.Language, po lang.PassOner, mutator lang.Language, c runner.Config, parse func([]byte) ([]lang.Mutant, error), root, pkg string, files map[string]string, funcs []string, listingBytes []byte, pl helperRun) (set map[lang.Mutant]bool, b []byte, problem string) {
	por, problem := helperRunOf(vcs, l, c, root, pkg, files, listingBytes, pl)
	if problem != "" {
		return nil, nil, problem
	}
	if pl.spared.any() && len(por.Mutants) == 0 {
		return nil, nil, ""
	}
	if r, ok := mutator.(running); ok { // its reruns alone stop where the helper's run does (#1903)
		r.limit = por.Limit
		mutator = r
	}
	h := po.PassOneFor(por)
	start := time.Now()
	b, problem = Report(vcs, l, h, c, root, pkg, files, funcs)
	ms := time.Since(start).Milliseconds()
	var done map[string][]byte
	if problem == "" {
		s := logPassOneStats(po, b, c, pkg, ms)
		if pl.known != nil && rerunsFollow(l, b, s.TimedOut) {
			pl.known(b)
		}
		done, problem = timedOutAlone(vcs, l, po, c, root, pkg, files, funcs, por, s.TimedOut)
	}
	if problem == "" {
		b, problem = resolvedWith(vcs, l, mutator, c, root, pkg, files, funcs, b, pl.unmutated, done)
	}
	if problem != "" {
		return nil, nil, problem
	}
	set, problem = Parse(parse, b)
	return set, b, problem
}

// rerunsFollow says whether helperSet reruns a mutant of the helper's report
// b alone: one of timedOut (timedOutAlone) or an unconfirmed one
// (resolvedWith).
func rerunsFollow(l lang.Language, b []byte, timedOut []lang.Mutant) bool {
	if len(timedOut) > 0 {
		return true
	}
	r, ok := l.(lang.Resolver)
	if !ok {
		return false
	}
	unconfirmed, _ := r.ParseUnconfirmed(b) // unreadable: resolvedWith reruns none
	return len(unconfirmed) > 0
}

// helperRunOf is the pass-one helper's run of pl, with listingBytes the
// listing of the mutants it runs (#1090, #1102).
func helperRunOf(vcs vcs.VCS, l lang.Language, c runner.Config, root, pkg string, files map[string]string, listingBytes []byte, pl helperRun) (lang.PassOneRun, string) {
	por := lang.PassOneRun{Listing: listingBytes, Limit: pl.unmutated.limit, CPULimit: pl.unmutated.cpu}
	if c.Slots != nil { // other packages run beside it: todd reruns its timeouts alone (#1427)
		por.Reruns = "defer"
	}
	if pl.selected {
		// The answer's limits hold a test the selection's map does not know
		// (#1903), and no run goes without a CPU limit (#1791).
		por.Tests, por.Limit, por.CPULimit = pl.tests, max(pl.limit, por.Limit), max(pl.cpu, por.CPULimit)
	}
	// Core applies the listed mutants' diffs (#1137). Parts can read a listing
	// that does not parse, as one with an errored mutant (Q101).
	var listed []lang.Mutant
	if listingBytes != nil { // nil: an adapter without a listing
		var err error
		if listed, err = l.ParseMutation(listingBytes); err != nil {
			return lang.PassOneRun{}, "todd could not read the mutation listing (" + err.Error() + ")"
		}
	}
	listed = slices.DeleteFunc(listed, func(m lang.Mutant) bool { return pl.spared.kept[m.ID] }) // before the plan (#2135)
	por.Mutated = map[string]string{}
	for _, m := range listed {
		src, problem := applied(root, files, m)
		if problem != "" {
			return lang.PassOneRun{}, problem
		}
		por.Mutated[m.ID] = src
	}
	// A run that carries its map plans each mutant against its own
	// covering tests (#1094), in place of the listing.
	if pl.cov.Units != nil {
		var problem string
		por.Mutants, problem = passOneMutants(vcs, l, c, root, files, pkg, listed, pl.cov, por.Tests)
		if problem != "" {
			return lang.PassOneRun{}, problem
		}
		por.Listing = nil
	} else if pl.spared.any() { // the listing has the kept mutants too
		for _, m := range listed {
			por.Mutants = append(por.Mutants, lang.PassOneMutant{Mutant: m, Tests: por.Tests})
		}
		por.Listing = nil
	}
	mapped, runs := map[string]bool{}, runsIn(pl.cov, pkg, l)
	for _, u := range pl.cov.Units {
		if runs(u.Package) {
			mapped[u.Test], mapped[lang.TopTest(u.Test)] = true, true
		}
	}
	sp := pl.spared.within(por.Tests)
	for i, pm := range por.Mutants {
		if _, open := pl.spared.only[pm.Mutant.ID]; open {
			por.Mutants[i] = sp.narrowed(inRun(pm, por.Tests), mapped)
		}
	}
	return por, ""
}

// logPassOneStats logs a pass-one helper report b's per-package counts, each
// mutant its type check removed and each mutant that fell back to a build of
// its own with the fallback's kind (#1092, #1118, #1119, #1165); ms is the
// run's wall time. It returns the stats it logged.
func logPassOneStats(po lang.PassOner, b []byte, c runner.Config, pkg string, ms int64) lang.PassOneStats {
	s := po.PassOneStats(b)
	c.Emit(domainevent.PassOneStatsRead{Package: pkg, Ms: ms, Reruns: s.Reruns, OwnBuilds: s.OwnBuilds, WholeFallback: s.WholeFallback, TypeCheckRemoved: s.TypeCheckRemoved, TypeCheckMs: s.TypeCheckMs, TypeCheckProblem: s.TypeCheckProblem, VetViews: s.VetViews, VetMs: s.VetMs, VetFindings: s.VetFindings, CPULimited: s.CPULimited})
	if s.WholeFallback {
		c.Emit(domainevent.PassOneFellBackWhole{Package: pkg, Output: strings.Join(s.WholeFallbackOutput, "\n")})
	}
	for _, m := range s.TypeCheckRemovedMutants {
		c.Emit(domainevent.MutantRemovedByTypeCheck{Package: pkg, File: m.File, Line: m.Line, Mutator: m.Mutator, ID: m.ID})
	}
	for _, m := range s.OwnBuildMutants {
		c.Emit(domainevent.MutantBuiltAlone{Package: pkg, File: m.File, Line: m.Line, Mutator: m.Mutator, ID: m.ID, Kind: m.Kind})
	}
	return s
}

// runPreamble runs the preamble of mutatorFor's run of the first shard to
// run, once before the runs (#974), when l is a lang.Preparer and some shard
// runs (a listing runs no test): un holds the limit by Q84's rule of their
// timed run (#1136), and times is what it took (#1075). Otherwise un is zero
// and times is nil.
func runPreamble(vcs vcs.VCS, l lang.Language, mutatorFor func(funcs []string) lang.Language, c runner.Config, root, pkg string, files map[string]string, shards [][]string, run []int) (un unmutated, times *domainevent.PreambleTimes, problem string) {
	p, ok := l.(lang.Preparer)
	if !ok || len(run) == 0 {
		return unmutated{}, nil, ""
	}
	funcs := shards[run[0]]
	mutator := mutatorFor(funcs)
	if _, listed := mutator.(listing); listed {
		return unmutated{}, nil, ""
	}
	argv, _ := mutator.Mutation(pkg, funcs)
	preArgv, file := p.Preamble(argv)
	start := time.Now()
	b, problem := Report(vcs, l, rerunning{mutator, preArgv, file}, c, root, pkg, files, funcs)
	if problem != "" {
		return unmutated{}, nil, problem
	}
	took := time.Since(start)
	timed, own, err := p.Times(b)
	if err != nil {
		return unmutated{}, nil, "todd could not read the mutation preamble (" + err.Error() + ")"
	}
	return unmutated{limit: runner.Limit(timed)}, &domainevent.PreambleTimes{Took: took, Timed: timed, Own: own}, ""
}

// planned is l's plan of a mutation run's argv when l is a lang.Planner
// (#400): a rerun alone (run.Mutant) and, with the tests checked, at the
// limit core gives (run.Limit, #1136). Otherwise the argv runs unchanged, so
// mutation composes neither across the lang boundary.
func planned(l lang.Language, argv []string, run lang.MutationRun) []string {
	if pl, ok := l.(lang.Planner); ok {
		return pl.Planned(argv, run)
	}
	return argv
}

// A mutator whose run needs files of its own beside the project — a helper
// program and its overlays — implements filesMutation; Report writes them into
// the shadow before the run (#1090).
type filesMutation interface {
	MutationFiles(pkg string, funcs []string) map[string][]byte
}

// stdinMutation is a mutator whose run gets an input on its stdin (#1813,
// Q148): Report passes it to that run. The run of another mutator has an
// empty stdin.
type stdinMutation interface {
	MutationStdin(pkg string, funcs []string) []byte
}

// Report is the report of SetBy's tool run: mutator's mutation run in a
// shadow copy without l's vendor folder (a wrapper hides it). It is the
// run's stdout where the run names no report file (#1809), and of a
// streamMutation the report event on it (#1812). A mutator that carries files
// of its own (filesMutation) has them written into the shadow too; a write
// that fails is a problem, and the tool does not run. The run of a
// stdinMutation gets its input on stdin (#1813).
func Report(vcs vcs.VCS, l, mutator lang.Language, c runner.Config, root, pkg string, files map[string]string, funcs []string) ([]byte, string) {
	b, problem := reportCut(vcs, l, mutator, c, root, pkg, files, funcs)
	if problem != "" {
		return nil, problem
	}
	return b, ""
}

// cutMutation is a streamMutation that sends each final verdict as it has it
// (#1732, #1811). CutReport reads these verdicts, one on each line, as a
// report.
type cutMutation interface {
	streamMutation
	CutReport(verdicts []byte) []byte
}

// reportCut is Report with, beside the problem of a run cut off at
// TODD_MUTATION_TIMEOUT or the check's deadline, the report of the verdicts
// that a cutMutation sent before the cut (#1732); nil for another mutator.
func reportCut(vcs vcs.VCS, l, mutator lang.Language, c runner.Config, root, pkg string, files map[string]string, funcs []string) ([]byte, string) {
	shadow, problem := runner.ShadowWith(vcs, root, files, runner.VendorOf(l)...)
	if problem != "" {
		return nil, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	argv, report := mutator.Mutation(pkg, funcs)
	if fm, ok := mutator.(filesMutation); ok {
		if err := runner.WriteFiles(shadow, fm.MutationFiles(pkg, funcs)); err != nil {
			return nil, "todd could not write the mutation tool's files (" + err.Error() + ")"
		}
	}
	if sm, ok := mutator.(stdinMutation); ok {
		c.Stdin = sm.MutationStdin(pkg, funcs)
	}
	path := filepath.Join(shadow, report)
	if report != "" { // "": the run answers on stdout, which holds nothing old (#1809)
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, "todd could not clear the mutation report (" + err.Error() + ")"
		}
	}
	// The tool has no limit of its own for the whole run: stop it at the limit.
	ran, err := runMutator(c, mutator, shadow, pkg, argv)
	var failed runner.ErrTestCommand
	switch {
	case ran.TimedOut:
		var cut []byte
		if cm, ok := mutator.(cutMutation); ok {
			cut = cm.CutReport(ran.Stdout) // the verdicts that arrived (#1811)
		}
		if ran.AtDeadline {
			return cut, "the mutation run was stopped at the check's deadline, TODD_DEADLINE (" + c.Deadline.String() + ")"
		}
		return cut, "the mutation run took longer than TODD_MUTATION_TIMEOUT (" + c.MutationTimeout.String() + ")"
	case errors.As(err, &failed):
		return nil, fmt.Sprintf("the mutation tool failed (exit %d): %s", failed.Exit, failed.Stderr)
	case err != nil:
		return nil, "todd could not run the mutation tool (" + err.Error() + "): check TODD_EXEC and that Docker or the toolchain runs"
	case ran.Exit != 0:
		return nil, fmt.Sprintf("the mutation tool failed (exit %d): %s", ran.Exit, ran.Stderr)
	}
	if report == "" {
		if _, ok := mutator.(streamMutation); ok && ran.Stdout == nil {
			return nil, "todd could not read the mutation report (the run sent none)"
		}
		return ran.Stdout, ""
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, "todd could not read the mutation report (" + err.Error() + ")"
	}
	return b, ""
}

// timedOutAlone reruns a deferring helper's timed-out mutants ms of run por
// in one helper run of their own, alone (#1427): their reports by id, for
// resolvedWith. None: no run.
func timedOutAlone(vcs vcs.VCS, l lang.Language, po lang.PassOner, c runner.Config, root, pkg string, files map[string]string, funcs []string, por lang.PassOneRun, ms []lang.Mutant) (map[string][]byte, string) {
	if len(ms) == 0 {
		return nil, ""
	}
	var b []byte
	var problem string
	alone(c, func() { b, problem = Report(vcs, l, po.PassOneFor(aloneRun(por, ms)), c, root, pkg, files, funcs) })
	if problem != "" {
		return nil, problem
	}
	done := map[string][]byte{}
	for _, m := range ms {
		done[m.ID] = b
	}
	return done, ""
}

// aloneRun is por's run of only its mutants ms, alone (#1427): each against
// its own tests at its own limits where por planned it, else at por's.
func aloneRun(por lang.PassOneRun, ms []lang.Mutant) lang.PassOneRun {
	own := map[string]lang.PassOneMutant{}
	for _, pm := range por.Mutants {
		own[pm.Mutant.ID] = pm
	}
	run := por
	run.Listing, run.Mutants, run.Reruns = nil, nil, "alone"
	for _, m := range ms {
		pm, ok := own[m.ID]
		if !ok {
			pm = lang.PassOneMutant{Mutant: m, Tests: por.Tests}
		}
		run.Mutants = append(run.Mutants, pm)
	}
	return run
}

// resolvedWith is report b of mutator's run with each unconfirmed mutant
// rerun alone, at un's limit (#974, #1788), under Q77's lock, and judged by
// its rerun (#754), when l is a lang.Resolver. A report that does not read
// stays b: Parse names it. done are the reports of reruns made already by
// mutant id: the helper's rerun alone of its timed-out mutants (#1427).
func resolvedWith(vcs vcs.VCS, l, mutator lang.Language, c runner.Config, root, pkg string, files map[string]string, funcs []string, b []byte, un unmutated, done map[string][]byte) ([]byte, string) {
	r, ok := l.(lang.Resolver)
	if !ok {
		return b, ""
	}
	ms, err := r.ParseUnconfirmed(b)
	if err != nil {
		return b, ""
	}
	argv, report := mutator.Mutation(pkg, funcs)
	reruns := maps.Clone(done)
	if reruns == nil {
		reruns = map[string][]byte{}
	}
	var problem string
	if len(ms) > 0 { // nothing to rerun keeps the package's slot (#1427)
		alone(c, func() {
			problem = rerunAlone(vcs, l, mutator, c, root, pkg, files, funcs, ms, argv, report, un, reruns)
		})
	}
	if problem != "" {
		return nil, problem
	}
	out, err := r.Resolve(b, reruns)
	if err != nil {
		return nil, "todd could not resolve the unconfirmed mutants (" + err.Error() + ")"
	}
	return out, ""
}

// rerunAlone reruns each of ms, mutator's run argv writing report, into
// reruns by id (#754).
func rerunAlone(vcs vcs.VCS, l, mutator lang.Language, c runner.Config, root, pkg string, files map[string]string, funcs []string, ms []lang.Mutant, argv []string, report string, un unmutated, reruns map[string][]byte) string {
	for _, m := range ms {
		rb, problem := Report(vcs, l, rerunning{mutator, planned(l, argv, lang.MutationRun{Mutant: m.ID, Limit: un.limit}), report}, c, root, pkg, files, funcs)
		if problem != "" {
			return problem
		}
		reruns[m.ID] = rb
		isM := func(x lang.Mutant) bool { return x.ID == m.ID }
		survived, _ := l.ParseSurvivors(rb) // errored alone: an error, neither
		killed, _ := l.ParseMutation(rb)
		s, k := slices.ContainsFunc(survived, isM), slices.ContainsFunc(killed, isM)
		c.Emit(domainevent.MutantRerunAlone{File: m.File, Line: m.Line, Mutator: m.Mutator, ID: m.ID, Detected: !s, TimedOut: !s && !k})
	}
	return ""
}

// logPassOne logs each mutant of a fresh pass-one report b of a
// lang.Resolver: killed, survived or unconfirmed (#754). Other adapters'
// reports fold a timeout into killed, and a listing ran no test: they log
// none.
func logPassOne(l, mutator lang.Language, c runner.Config, b []byte) {
	r, ok := l.(lang.Resolver)
	if _, listed := mutator.(listing); !ok || listed {
		return
	}
	killed, _ := l.ParseMutation(b) // unreadable: Parse names it
	survived, _ := l.ParseSurvivors(b)
	unconfirmed, _ := r.ParseUnconfirmed(b)
	for outcome, ms := range map[string][]lang.Mutant{"killed": killed, "survived": survived, "unconfirmed": unconfirmed} {
		for _, m := range ms {
			c.Emit(domainevent.MutantMetPassOne{File: m.File, Line: m.Line, Mutator: m.Mutator, ID: m.ID, Outcome: outcome})
		}
	}
}

// shardsOf splits funcs across at most n mutation runs, round robin
// (#754): each function in exactly one. The whole package (nil) is one run.
func shardsOf(funcs []string, n int) [][]string {
	if funcs == nil {
		return [][]string{nil}
	}
	shards := make([][]string, min(n, len(funcs)))
	for i, f := range funcs {
		shards[i%len(shards)] = append(shards[i%len(shards)], f)
	}
	return shards
}

// rerunning is a language adapter whose mutation run is argv, writing
// report.
type rerunning struct {
	lang.Language
	argv   []string
	report string
}

func (r rerunning) Mutation(string, []string) ([]string, string) { return r.argv, r.report }

// Parse are the mutants parse reads from report b.
func Parse(parse func([]byte) ([]lang.Mutant, error), b []byte) (map[lang.Mutant]bool, string) {
	mutants, err := parse(b)
	if err != nil {
		return nil, "todd could not read the mutation report (" + err.Error() + ")"
	}
	set := map[lang.Mutant]bool{}
	for _, m := range mutants {
		set[m] = true
	}
	return set, ""
}

// SurvivorsBy are the mutants of targets (package dir -> functions) on
// lines keep accepts that no test detects, with files (path -> content) in
// place: first each package's own tests, in PassOneBy's runs with s's
// choice of tests and mutated set (files and what the run needs, #1362),
// then the tests that ran their lines, with l. The choice wraps l for pass
// one only; a wrapper hides l's optional interfaces, so pass 2 runs l
// (Q80).
func SurvivorsBy(broker runner.MapsBroker, vcs vcs.VCS, l lang.Language, s Selection, c runner.Config, root string, files, mutated map[string]string, targets map[string]cycle.Target, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	left, problem := PassOneBy(broker, vcs, targets, l, s, c, root, mutated, keep)
	if problem != "" {
		return nil, problem
	}
	return PassTwo(broker, vcs, left, l, c, root, files)
}

// PassTwo keeps the mutants of pass one's survivors left that the
// project's tests do not detect either (SurvivingAllTests), with files in
// place.
func PassTwo(broker runner.MapsBroker, vcs vcs.VCS, left []lang.Mutant, l lang.Language, c runner.Config, root string, files map[string]string) ([]lang.Mutant, string) {
	left, problem := SurvivingAllTests(broker, vcs, l, c, root, files, left)
	if problem != "" {
		return nil, "the second mutation pass failed, which should not happen as the runs before it worked: " + problem
	}
	return left, ""
}

// PassOneBy are the mutants of targets (package dir -> functions) on lines
// keep accepts that each package's own tests do not detect, in the
// mutation run of s's choice of tests for it (#1362), with mutated set
// (files and what the run needs). A package whose choice runs no test runs
// none: its mutants are listed with s's language's listing, and all survive
// (#1236). Of a package that has no test, the helper also type-checks the
// listed mutants, and those that compile survive (#2130, setByCheck); if it
// cannot tell, the package runs as any other.
func PassOneBy(broker runner.MapsBroker, vcs vcs.VCS, targets map[string]cycle.Target, l lang.Language, s Selection, c runner.Config, root string, mutated map[string]string, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	c, slots := slotsOf(l, c)
	return passOneIn(targets, slots, keep, func(pkg string, names []string) (map[lang.Mutant]bool, string) {
		names = slices.Sorted(slices.Values(names)) // SetBy's order, so For chooses once
		if po, ok := s.checker(l, c, pkg); ok {
			set, told, problem := setByCheck(vcs, l, po, s, c, root, pkg, mutated, names)
			if told || problem != "" {
				return set, problem
			}
		}
		if !s.choosesNone(pkg, names) {
			return SetBy(broker, vcs, l, s, c, s.l.ParseSurvivors, root, pkg, mutated, names)
		}
		ls := s.listing(l)
		return setOf(vcs, l, func([]string) lang.Language {
			return ls
		}, c, l.ParseMutation, root, pkg, mutated, names)
	})
}

// choosesNone says whether s's run of pkg's funcs runs no test: its
// language runs only some, and For chooses none (#1236).
func (s Selection) choosesNone(pkg string, funcs []string) bool {
	if _, ok := s.l.(lang.TestsMutator); !ok {
		return false
	}
	ch := s.For(pkg, funcs)
	return ch.Tests != nil && len(ch.Tests) == 0
}

// listing is what lists the mutants of s's runs: its language's own
// listing when it lists them (diff mode, #1102), else l's whole package.
func (s Selection) listing(l lang.Language) lang.Language {
	if lm, ok := s.l.(listingMutator); ok {
		return listing{ownList{lm.Listing()}}
	}
	return listing{l}
}

// ownList is a language adapter whose mutation run already lists the
// mutants, so a listing of it is known as one (#1791).
type ownList struct{ lang.Language }

func (l ownList) MutantList(dir string, funcs []string) ([]string, string) {
	return l.Mutation(dir, funcs)
}

// passOneIn is PassOneBy with set's mutants of each package's functions
// (nil: every function), each package run in one of slots (#1427).
func passOneIn(targets map[string]cycle.Target, slots *semaphore.Weighted, keep func(lang.Mutant) bool, set func(pkg string, names []string) (map[lang.Mutant]bool, string)) ([]lang.Mutant, string) {
	pkgs := slices.Sorted(maps.Keys(targets))
	sets, problems := make([]map[lang.Mutant]bool, len(pkgs)), make([]string, len(pkgs))
	packagesIn(slots, len(pkgs), func(i int) {
		t := targets[pkgs[i]]
		names := t.Funcs
		if t.Whole {
			names = nil
		}
		sets[i], problems[i] = set(pkgs[i], names)
	})
	var left []lang.Mutant
	for i := range pkgs {
		if problems[i] != "" {
			return nil, problems[i]
		}
		for m := range sets[i] {
			if keep(m) {
				left = append(left, m)
			}
		}
	}
	return left, ""
}

// SurvivingAllTests keeps the mutants that the project's tests do not
// detect either, with files (path -> content) in place and each mutant
// applied to its file. Mutation runs only the tests of the mutated package;
// tests elsewhere, e.g. of a binary they build, may detect a mutant (#118).
// Each mutant meets only the tests that ran its statement, or a line
// standing for it (Q102, Q105); a statement no test ran survives without a
// run. At most GOMAXPROCS runs at a time (default: one per CPU).
func SurvivingAllTests(broker runner.MapsBroker, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, mutants []lang.Mutant) ([]lang.Mutant, string) {
	left, _, problem := DetectedBy(broker, vcs, l, c, root, files, mutants)
	return left, problem
}

// DetectedBy is SurvivingAllTests with the unit that detected each
// detected mutant, where one can be told (#549).
func DetectedBy(broker runner.MapsBroker, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, mutants []lang.Mutant) ([]lang.Mutant, map[lang.Mutant]lang.UnitID, string) {
	cov, problem := testrun.UnitsMap(broker.For(vcs, l, c), root, files)
	if problem != "" {
		return nil, nil, problem
	}
	return DetectedIn(vcs, l, c, root, files, mutants, cov)
}

// DetectedIn is DetectedBy with the coverage map cov: each mutant meets
// only the units of cov that ran its statement, less those the detection
// map (#658, Q94) records as not detecting it under the same production
// code and test id. A mutant that survives a run records every unit that
// ran it; a run that detects it or times out records nothing. A
// confirmation run (Q89) reads nothing. The "pass 2 mutant" lines and
// the survivors of one call are in (file, line, id) order, whichever run
// ends first and whatever order pass one's set gave (#1889).
func DetectedIn(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, mutants []lang.Mutant, cov lang.CoverageMap) ([]lang.Mutant, map[lang.Mutant]lang.UnitID, string) {
	mutants = lang.OrderedMutants(mutants)
	ider, ok := l.(testIDer)
	test := func(path string) bool { return l.Classify(path) == lang.Test }
	oc := c.Outcomes.Start(vcs, c).Production(test)
	if !ok || oc == nil {
		return detectedIn(vcs, l, c, root, files, mutants, func(int) lang.CoverageMap { return cov })
	}
	production := maps.Clone(files)
	maps.DeleteFunc(production, func(path, _ string) bool { return test(path) })
	idOf := unitIDs(l, ider, root, cov, files)
	command := func(m lang.Mutant) outcomes.Command {
		return func(func([]lang.Unit) time.Duration) []string {
			return []string{"detection map, pass two", m.File, m.ID}
		}
	}
	undetected := make([]map[string]bool, len(mutants))
	covs := make([]lang.CoverageMap, len(mutants))
	for i, m := range mutants {
		undetected[i] = map[string]bool{}
		var ids []string
		if b, whose, ok := oc.ReportFrom(production, command(m)); ok && !c.Confirm {
			c.Emit(domainevent.StoreHitOfMutant{Store: "map pass two", File: m.File, Mutant: m.ID, Clone: whose})
			_ = json.Unmarshal(b, &ids) // a report todd wrote: a list of strings
		}
		for _, id := range ids {
			undetected[i][id] = true
		}
		covs[i] = cov
		covs[i].Units = slices.DeleteFunc(slices.Clone(cov.Units), func(u lang.Unit) bool { return undetected[i][idOf(u)] })
	}
	left, by, fulls, problem := detectedPlanned(vcs, l, c, root, files, mutants, func(i int) lang.CoverageMap { return covs[i] })
	for i, m := range mutants {
		if !slices.Contains(left, m) { // detected, timed out or a problem (no survivors): nothing to record
			continue
		}
		for _, u := range fulls[i].Among { // the units that met it
			if id := idOf(u); id != "" {
				undetected[i][id] = true
			}
		}
		b, _ := json.Marshal(slices.Sorted(maps.Keys(undetected[i]))) // strings: no error
		oc.PutReport(production, command(m), b)
	}
	return left, by, problem
}

// unitIDs gives each unit of cov its test id (#656), by its top-level test
// in its package dir with files in place; "" if the package's test files
// do not parse.
func unitIDs(l lang.Language, ider testIDer, root string, cov lang.CoverageMap, files map[string]string) func(lang.Unit) string {
	byDir := map[string]map[string]string{}
	return func(u lang.Unit) string {
		dir := filepath.FromSlash(cov.Packages[u.Package])
		ids, ok := byDir[dir]
		if !ok {
			ids, _ = packageTestIDs(l, ider, root, dir, files)
			byDir[dir] = ids
		}
		return ids[lang.TopTest(u.Test)]
	}
}

// detectedIn is DetectedIn with each mutant's own coverage map, covOf(i)
// for mutants[i] (#658).
func detectedIn(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, mutants []lang.Mutant, covOf func(int) lang.CoverageMap) ([]lang.Mutant, map[lang.Mutant]lang.UnitID, string) {
	left, by, _, problem := detectedPlanned(vcs, l, c, root, files, mutants, covOf)
	return left, by, problem
}

// detectedPlanned is detectedIn with each mutant's full plan: the units
// that met it, the killer's hint aside (#920).
func detectedPlanned(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, mutants []lang.Mutant, covOf func(int) lang.CoverageMap) ([]lang.Mutant, map[lang.Mutant]lang.UnitID, []covermap.Plan, string) {
	c.FirstFailure = true                 // a mutant's run only asks whether any test fails (Q80)
	killers := cachedir.LoadKillers(root) // the unit that last detected each mutant (#230, Q68)
	// before the runs: parses are not safe for parallel use; fulls without
	// the hint: what a check runs before it knows a killer (#349)
	plans, fulls, dropped, problem := plansOf(vcs, l, c, root, files, mutants, covOf, killers)
	if problem != "" {
		return nil, nil, nil, problem
	}
	survives := make([]bool, len(mutants))
	problems := make([]string, len(mutants))
	detected := make([]lang.UnitID, len(mutants)) // by its first failing unit; zero if none can be told
	took := make([]time.Duration, len(mutants))
	limit := runtime.GOMAXPROCS(0)
	runner.Parallel(len(mutants), limit, func(i int) {
		p := plans[i]
		if p.Skip {
			survives[i] = !dropped[i]
			return
		}
		start := time.Now()
		defer func() { took[i] = time.Since(start) }()
		survives[i], detected[i], problems[i] = runMutant(vcs, l, c, root, files, mutants[i], p, fulls[i])
	})
	var left []lang.Mutant
	by := map[lang.Mutant]lang.UnitID{}
	for i, m := range mutants {
		if problems[i] != "" { // the others' results stay: logged, their killers saved (#1271)
			if problem == "" {
				problem = problems[i]
			}
			continue
		}
		if !plans[i].Skip {
			c.Emit(domainevent.MutantNeededPassTwo{File: m.File, Line: m.Line, Mutator: m.Mutator, ID: m.ID, Units: len(fulls[i].Among), Survived: survives[i], Package: detected[i][0], Test: detected[i][1], Took: took[i]})
		}
		if survives[i] {
			left = append(left, m)
		}
		if detected[i] == (lang.UnitID{}) {
			delete(killers, m.ID)
		} else {
			killers[m.ID], by[m] = detected[i], detected[i]
		}
	}
	_ = cachedir.SaveKillers(root, killers) // a lost store costs runs, never a verdict
	if problem != "" {
		return nil, nil, nil, problem
	}
	return left, by, fulls, ""
}

// applied is m's file with m's diff applied: the file from files, or read
// under root when the edit did not change it (#429). A diff that does not
// apply is the problem.
func applied(root string, files map[string]string, m lang.Mutant) (string, string) {
	src, ok := files[filepath.Clean(m.File)]
	if !ok {
		b, _ := os.ReadFile(filepath.Join(root, m.File)) // unreadable: the diff does not apply
		src = string(b)
	}
	mutated, err := judge.ApplyDiff(src, m.Diff)
	if err != nil {
		return "", fmt.Sprintf("todd could not apply the mutant %s:%d %s (%s)", m.File, m.Line, m.Mutator, err)
	}
	return mutated, ""
}

// storedTiers is the stored run of units as runMutant stores it without a
// hint (#1291): the fast tier's, then the slow tier's when the fast one
// passed.
func storedTiers(vcs vcs.VCS, l lang.Language, c runner.Config, set map[string]string, units []lang.Unit) (outcomes.Outcome, bool) {
	fast, slow := tiers(units)
	if len(fast) == 0 || len(slow) == 0 {
		return runner.StoredUnits(vcs, l, c, set, units)
	}
	if o, ok := runner.StoredUnits(vcs, l, c, set, fast); o.Result != lang.Green { // a miss has no result
		return o, ok
	}
	return runner.StoredUnits(vcs, l, c, set, slow)
}

// runMutant runs mutant m on files as plan p says; full is p without the
// hint. It says whether m survived and the unit that detected it, where
// one can be told.
func runMutant(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, m lang.Mutant, p, full covermap.Plan) (survived bool, detector lang.UnitID, problem string) {
	mutated, problem := applied(root, files, m)
	if problem != "" {
		return false, lang.UnitID{}, problem
	}
	set := maps.Clone(files)
	set[filepath.Clean(m.File)] = mutated
	if p.Alone != nil {
		if o, ok := storedTiers(vcs, l, c, set, full.Rest); ok { // all its units, stored before the hint
			return o.Result == lang.Green, covermap.FirstFailed(full.Among, o.Units), ""
		}
		o, problem := runner.UnitsOutcome(vcs, l, runner.UnitsLimit(c, p.Alone), root, set, p.Alone)
		if Detected(o.Result, o.Cause) { // a problem leaves no result
			return false, covermap.FirstFailed(p.Alone, o.Units), problem
		}
	}
	// The units of packages under 30 s run first; a slower package's run
	// only for a mutant they leave alive (#1291).
	if fast, slow := tiers(p.Rest); len(fast) > 0 && len(slow) > 0 {
		o, problem := runner.UnitsOutcome(vcs, l, runner.UnitsLimit(c, fast), root, set, fast)
		detected := Detected(o.Result, o.Cause)
		c.Emit(domainevent.MutantRanInTiers{File: m.File, Line: m.Line, ID: m.ID, Fast: len(fast), Slow: len(slow), SlowRan: !detected})
		if detected {
			return false, covermap.FirstFailed(p.Among, o.Units), problem
		}
		p.Rest = slow
	}
	o, problem := runner.UnitsOutcome(vcs, l, runner.UnitsLimit(c, p.Rest), root, set, p.Rest)
	return !Detected(o.Result, o.Cause), covermap.FirstFailed(p.Among, o.Units), problem
}

// tiers splits units into those of packages whose units take under 30 s by
// the map and the rest (#1291).
func tiers(units []lang.Unit) (fast, slow []lang.Unit) {
	took := map[string]time.Duration{}
	for _, u := range units {
		took[u.Package] += u.Elapsed
	}
	for _, u := range units {
		if took[u.Package] < 30*time.Second {
			fast = append(fast, u)
		} else {
			slow = append(slow, u)
		}
	}
	return fast, slow
}

// MutantResult is a Q71 mutant run through the check's outcome cache: a
// run stored before does not run again, a new one is stored the moment it
// ends (Q74). A confirmation run (Q89) takes none and runs alone. A run in
// which no test ran caught nothing: Green (#707).
func MutantResult(vcs vcs.VCS, problems []string, i int, l lang.Language, c runner.Config, root string, set map[string]string, units func(lang.Mutant) []lang.Unit, m lang.Mutant) lang.Result {
	r, _ := mutantResultHit(vcs, problems, i, l, c, root, set, units, m)
	return r
}

// mutantResultHit is MutantResult with whether its result came from the
// store (#1739).
func mutantResultHit(vcs vcs.VCS, problems []string, i int, l lang.Language, c runner.Config, root string, set map[string]string, units func(lang.Mutant) []lang.Unit, m lang.Mutant) (lang.Result, bool) {
	if c.Outcomes != nil && c.Outcomes.Root != root {
		c.Outcomes = nil // the store keys a run by the check's root: another root's tree is no key of it (#1295)
	}
	oc := c.Outcomes.Start(vcs, c)
	command := runner.UnitsOutcomeCommand(l, c, units(m))
	if o, whose, ok := oc.GetFrom(set, command); ok && !c.Confirm {
		c.Emit(domainevent.StoreHitOfMutant{Store: "mutant", File: m.File, Mutant: m.ID, Clone: whose})
		return o.Result, true
	}
	r, cause, results, problem := c.Rerun(func() (lang.Result, string, map[lang.UnitID]bool, string) {
		return runner.UnitsRunBy(vcs, l, c, root, set, units(m))
	})
	o := outcomes.Outcome{Result: r, Cause: cause, Units: results}
	oc.Put(set, command, o)
	problems[i] = problem
	if !Detected(o.Result, o.Cause) {
		return lang.Green, false
	}
	return r, false
}

// AtStatement is mutant m, from source src, at the start of its statement,
// where coverage counts it: a switch runs its case lines (#331).
func AtStatement(l lang.Language, src []byte, m lang.Mutant) lang.Mutant {
	stmts, _ := l.StatementLines(src) // unreadable: it does not build either
	if s, ok := stmts[m.Line]; ok {
		m.Line = s
	}
	return m
}

// listing is a language adapter whose mutation run only lists the mutants.
type listing struct{ lang.Language }

func (l listing) Mutation(dir string, funcs []string) ([]string, string) {
	return l.MutantList(dir, funcs)
}

// running is a language adapter whose mutation run runs only its tests.
type running struct {
	lang.Language
	t     lang.TestsMutator
	tests []string
	limit time.Duration
}

func (l running) Mutation(dir string, funcs []string) ([]string, string) {
	return l.t.TestsMutation(dir, funcs, l.tests, l.limit)
}

// listingMutator is a mutator that lists exactly its run's mutants: a diff-mode
// run lists only the changed lines, in its base repo (#1102). The pass-one
// helper lists its set with Listing; a mutator without it lists l's whole
// package (listing{l}).
type listingMutator interface {
	Listing() lang.Language
}

// Detected says whether a run with a mutant in place, of result r and
// cause, detected it (GLOSSARY.md): it is not green, unless no test ran in
// it (#707), as when the tests chosen for it are gone after a cut.
func Detected(r lang.Result, cause string) bool {
	return r != lang.Green && cause != "zero-tests"
}
