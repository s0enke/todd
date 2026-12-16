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

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/runner"
)

// List are the mutants of package pkg in a shadow copy of root (with
// files set), only of the functions funcs unless nil; no test runs (#223).
func List(l lang.Language, c runner.Config, root string, files map[string]string, pkg string, funcs []string) ([]lang.Mutant, string) {
	ls := listing{l}
	set, problem := setOf(l, func([]string) lang.Language { return ls }, func() helperRun { return helperRun{listing: ls} }, c, l.ParseMutation, root, pkg, files, funcs)
	return slices.Collect(maps.Keys(set)), problem
}

// Caught says for each mutant whether one of the units chosen for it fails
// with the mutant applied in a shadow copy of root (with files set) (Q71).
// A run stops at twice the unmutated run of all those units plus 10 s
// (#335; Q56 times only the test binary, these runs build it too): a
// mutant that hangs times out, which counts as caught.
//
// It sends the mutants whose units are all of one test package through one
// pass-one run of that package, each mutant against its own
// tests, when l is a lang.PassOner and c.PassOne is on (#1148). packages maps
// a unit's package to its dir, as a coverage map's Packages does; a nil map
// runs every mutant alone.
func Caught(l lang.Language, c runner.Config, packages map[string]string, root string, files map[string]string, mutants []lang.Mutant, units func(lang.Mutant) []lang.Unit) ([]bool, string) {
	return caughtIn(l, c, packages, root, files, mutants, units, nil, nil)
}

// CaughtSettled is Caught with how many mutants pass one settled, so no run
// of their own followed (#1350).
func CaughtSettled(l lang.Language, c runner.Config, packages map[string]string, root string, files map[string]string, mutants []lang.Mutant, units func(lang.Mutant) []lang.Unit) ([]bool, int, string) {
	return caughtSettledIn(l, c, packages, root, files, mutants, units, nil, nil)
}

// caughtIn is Caught with an optional per-unit-set limit cache. A
// confirmation (Confirming) runs the lost one at a time (lost.FirstConfirmed),
// so a cache lets it time each unit set once and reuse that limit instead of
// timing the same set for every mutant (#549). A nil cache times every call,
// as a plain Caught does.
func caughtIn(l lang.Language, c runner.Config, packages map[string]string, root string, files map[string]string, mutants []lang.Mutant, units func(lang.Mutant) []lang.Unit, timed map[string]time.Duration, mu *sync.Mutex) ([]bool, string) {
	out, _, problem := caughtSettledIn(l, c, packages, root, files, mutants, units, timed, mu)
	return out, problem
}

// caughtSettledIn is caughtIn with how many mutants pass one settled.
func caughtSettledIn(l lang.Language, c runner.Config, packages map[string]string, root string, files map[string]string, mutants []lang.Mutant, units func(lang.Mutant) []lang.Unit, timed map[string]time.Duration, mu *sync.Mutex) ([]bool, int, string) {
	out := make([]bool, len(mutants))
	if len(mutants) == 0 {
		return out, 0, ""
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
	var green bool
	c.TestTimeout, green = confirmLimit(l, c, root, files, all, timed, mu)
	c.FirstFailure = true // the mutants' runs only ask whether any test fails (Q80)
	done := make([]bool, len(mutants))
	if po, ok := l.(lang.PassOner); ok && c.PassOne && packages != nil && green { // a timing run that is not green leaves each mutant to its own run (#1205)
		passOneCaught(l, po, c, packages, root, files, mutants, units, out, done)
	}
	settled := 0
	for _, d := range done {
		if d {
			settled++
		}
	}
	problems := make([]string, len(mutants))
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
		r := MutantResult(problems, i, l, c, root, set, units, m)
		out[i] = r != lang.Green
	})
	for _, problem := range problems {
		if problem != "" {
			return nil, settled, problem
		}
	}
	return out, settled, ""
}

// passOneCaught decides through pass one each mutant that has units, all of
// one test package, whatever package its file is in (#1148): one helper run
// per test package, each mutant against its own tests at c's limit. A mutant
// the report names as killed is caught, one it names as survived is not, and
// both are done. A run that fails, or a mutant the report does not name, is
// left to its own run, as is a mutant whose units span test packages. Core
// applies each mutant's diff and sends the mutated files in the run (#1137); a
// mutant whose diff does not apply is left to its own run, which reports it.
// A run that reads logs the helper's stats as Set does (#1169), and a mutant
// its type check removed does not compile, so it is caught and done. caughtIn
// calls it only after a green timing run of the mutants' units, so each run
// is Checked and the helper skips its baseline (#1205).
func passOneCaught(l lang.Language, po lang.PassOner, c runner.Config, packages map[string]string, root string, files map[string]string, mutants []lang.Mutant, units func(lang.Mutant) []lang.Unit, out, done []bool) {
	groups := map[string][]int{}
	srcs := make([]string, len(mutants))
	for i, m := range mutants {
		us := units(m)
		var problem string
		srcs[i], problem = applied(root, files, m)
		if problem == "" && len(us) > 0 && !slices.ContainsFunc(us, func(u lang.Unit) bool { return packages[u.Package] != packages[us[0].Package] }) {
			groups[packages[us[0].Package]] = append(groups[packages[us[0].Package]], i)
		}
	}
	for dir, is := range groups {
		run := lang.PassOneRun{Limit: c.TestTimeout, Checked: true, Mutated: map[string]string{}}
		for _, i := range is {
			run.Mutated[mutants[i].ID] = srcs[i]
			var tests []string
			for _, u := range units(mutants[i]) {
				tests = append(tests, u.Test)
			}
			run.Mutants = append(run.Mutants, lang.PassOneMutant{Mutant: mutants[i], Tests: tests})
		}
		start := time.Now()
		b, problem := Report(l, po.PassOneFor(run), c, root, dir, files, nil) // a failed run has no report: it names none
		var removed []lang.PassOneRemoved
		if problem == "" {
			removed = logPassOneStats(po, b, c, dir, time.Since(start).Milliseconds()).TypeCheckRemovedMutants
		}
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
			k := slices.ContainsFunc(killed, isM)
			out[i], done[i] = k, k || slices.ContainsFunc(survived, isM)
			if done[i] {
				named[k]++
			}
		}
		c.LogLine("pass 1 caught", "package", dir, "mutants", len(is), "killed", named[true], "survived", named[false], "removed", nRemoved, "fallback", len(is)-named[true]-named[false]-nRemoved, "problem", problem)
	}
}

// confirmLimit times the unmutated run of all and returns twice it plus 10 s
// (#335), the limit a mutant's run stops at, and whether that run was green
// (#1205). With a cache it times a unit set once and reuses that limit (#549);
// the mutex guards the map, which several callers may reach. A cached limit
// reports not green.
func confirmLimit(l lang.Language, c runner.Config, root string, files map[string]string, all []lang.Unit, timed map[string]time.Duration, mu *sync.Mutex) (time.Duration, bool) {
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
	r, _, _ := runner.UnitsResult(l, c, root, files, all) // a problem shows again in the mutants' runs
	d := runner.Limit(time.Since(start))
	if mu != nil {
		mu.Lock()
		timed[key] = d
		mu.Unlock()
	}
	return d, r == lang.Green
}

// Confirming is Caught as a confirmation run (Q89, #549), for
// lost.FirstConfirmed: alone, past the outcome store, timing each unit set
// once across the one-at-a-time runs.
func Confirming(l lang.Language, c runner.Config, root string, files map[string]string) func([]lang.Mutant, func(lang.Mutant) []lang.Unit) ([]bool, string) {
	c.Confirm = true
	timed := map[string]time.Duration{}
	var mu sync.Mutex
	return func(ms []lang.Mutant, units func(lang.Mutant) []lang.Unit) ([]bool, string) {
		return caughtIn(l, c, nil, root, files, ms, units, timed, &mu)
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

// SetBy is Set with s's choice of tests for each run (#1362): the run's
// argv, and the pass-one helper's tests, limit and map, come from For's
// Choice. A language that cannot run only some tests runs its own run.
func SetBy(l lang.Language, s Selection, c runner.Config, parse func([]byte) ([]lang.Mutant, error), root, pkg string, files map[string]string, funcs []string) (map[lang.Mutant]bool, string) {
	_, selects := s.l.(lang.TestsMutator)
	choice := func(funcs []string) Choice {
		if !selects {
			return Choice{}
		}
		return s.For(pkg, funcs)
	}
	mutatorFor := func(funcs []string) lang.Language { return s.run(pkg, funcs) }
	plan := func() helperRun {
		h := helperRun{listing: s.listing(l)}
		if ch := choice(funcs); ch.Tests != nil {
			h.tests, h.limit, h.selected, h.cov = ch.Tests, ch.Limit, true, s.f.Map
		}
		return h
	}
	return setOf(l, mutatorFor, plan, c, parse, root, pkg, files, funcs)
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

// Set is the mutants parse reads from the report of mutator's mutation
// run on the production files of package pkg in a shadow copy of root
// (with files set) for l, which mutator may wrap (#477); only the
// functions funcs unless nil. For a lang.Resolver the functions split
// across up to GOMAXPROCS runs at once (#754): a load timeout there only
// costs a rerun alone, it never fakes a kill (Q106); the reruns start once
// every run ended. Each run's report goes through the check's outcome
// cache: a call stored before does not run again; a call is stored only
// once its report reads, so a timeout, a failure or an unreadable report
// runs again (#350, Q74).
func Set(l, mutator lang.Language, c runner.Config, parse func([]byte) ([]lang.Mutant, error), root, pkg string, files map[string]string, funcs []string) (map[lang.Mutant]bool, string) {
	plan := func() helperRun {
		var pl helperRun
		pl.listing, pl.tests, pl.limit, pl.selected = passOneSetup(l, mutator, pkg, funcs)
		if cr, ok := pickedFor(mutator, pkg, funcs).(coveredRun); ok {
			pl.cov = cr.CoverageMap()
		}
		return pl
	}
	return setOf(l, func([]string) lang.Language { return mutator }, plan, c, parse, root, pkg, files, funcs)
}

// helperRun is what the pass-one helper runs (#1102): the mutator whose
// report lists exactly the run's mutants, and for a run of some tests
// (selected) those tests, their limit and the map they came from (#1094).
type helperRun struct {
	listing  lang.Language
	tests    []string
	limit    time.Duration
	selected bool
	cov      lang.CoverageMap
}

// setOf is Set with mutatorFor's mutator for a run of some of funcs, and
// plan for the pass-one helper's run of them all (#1362).
func setOf(l lang.Language, mutatorFor func(funcs []string) lang.Language, plan func() helperRun, c runner.Config, parse func([]byte) ([]lang.Mutant, error), root, pkg string, files map[string]string, funcs []string) (map[lang.Mutant]bool, string) {
	oc := c.Outcomes.Start(c)
	slices.Sort(funcs) // the same call, the same command (#347)
	procs := runtime.GOMAXPROCS(0)
	if _, ok := l.(lang.Resolver); !ok {
		procs = 1 // one run: a timeout under load would count as a kill (Q106)
	}
	shards := shardsOf(funcs, procs)
	p, parted := l.(lang.Partitioner)
	mutator := mutatorFor(funcs)
	if _, listed := mutator.(listing); listed {
		parted = false
	}
	if parted {
		shards = slices.Repeat([][]string{funcs}, procs) // the package or its functions, in parts (#980, #1042)
	}
	po, isPassOner := l.(lang.PassOner)
	// The helper reproduces the mutator's run (#1090): its mutants and its tests.
	// A mutator that wraps l — diff mode (#361) or test selection (#497) —
	// restricts both; plan takes the restricted listing and the selection
	// from it, so the helper runs exactly that set (#1102).
	eligible := isPassOner && c.PassOne
	pl := helperRun{listing: listing{l}}
	if eligible {
		shards = [][]string{funcs} // the helper is one run of the whole package, so one store key (#1099)
		pl = plan()
	}
	listingMut, cov := pl.listing, pl.cov
	command := func(i int) outcomes.Command {
		return func(func([]lang.Unit) time.Duration) []string {
			if eligible {
				return helperArgv(mutator, po, cov, pkg, funcs)
			}
			argv, _ := mutatorFor(shards[i]).Mutation(pkg, shards[i])
			if parted {
				argv = append(argv, fmt.Sprintf("part %d/%d deal 2", i, len(shards))) // the key only; deal 2: no phantom checksum (#980)
			}
			return argv
		}
	}
	set, run, problem := storedSet(oc, c, parse, files, command, len(shards))
	if problem != "" {
		return nil, problem
	}
	var parts []map[string]string
	var listingBytes []byte
	if parted && run != nil { // a part to run: the listing splits them
		var problem string
		if listingBytes, parts, problem = partsOf(l, listingMut, p, c, root, pkg, files, funcs, len(shards)); problem != "" {
			return nil, problem
		}
	}
	pre, preamble, problem := preambled(l, mutatorFor, c, root, pkg, files, shards, run)
	if problem != "" {
		return nil, problem
	}
	passOne := eligible && pre != nil
	path := "wrapper"
	if passOne {
		path = "helper"
	}
	if _, listed := mutator.(listing); listed {
		path = "listing"
	}
	c.LogLine("pass 1 run", append([]any{"package", pkg, "shards", len(shards), "stored", len(shards) - len(run), "whole", funcs == nil, "path", path}, preamble...)...)
	if passOne {
		more, b, problem := helperSet(l, po, mutator, c, parse, root, pkg, files, funcs, pre, listingBytes, pl)
		if problem != "" {
			return nil, problem
		}
		oc.PutReport(files, command(run[0]), b) // store only a report that read, keyed as the re-check reads it (Q74, #350, #1099)
		return more, ""
	}
	reports, problems := make([][]byte, len(shards)), make([]string, len(shards))
	runner.Parallel(len(run), len(run), func(j int) {
		i := run[j]
		m := mutatorFor(shards[i])
		argv, report := m.Mutation(pkg, shards[i])
		in := map[string]string{}
		maps.Copy(in, files)
		if parts != nil {
			argv = p.Part(argv)
			maps.Copy(in, parts[i])
		}
		reports[i], problems[i] = Report(l, rerunning{m, planned(l, argv, lang.MutationRun{Prepared: pre}), report}, c, root, pkg, in, shards[i])
	})
	for _, i := range run {
		more, b, problem := shardRead(l, mutatorFor(shards[i]), c, parse, root, pkg, files, shards[i], pre, reports[i], problems[i])
		if problem != "" {
			return nil, problem
		}
		oc.PutReport(files, command(i), b)
		maps.Copy(set, more)
	}
	return set, ""
}

// shardRead reads report b of m's run of funcs, or its problem, into a set
// once resolved, with the resolved report (#974).
func shardRead(l, m lang.Language, c runner.Config, parse func([]byte) ([]lang.Mutant, error), root, pkg string, files map[string]string, funcs []string, pre, b []byte, problem string) (map[lang.Mutant]bool, []byte, string) {
	if problem == "" {
		logPassOne(l, m, c, b)
		b, problem = resolved(l, m, c, root, pkg, files, funcs, b, pre)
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
		b, ok := oc.Report(files, command(i))
		if !ok {
			run = append(run, i)
			continue
		}
		c.LogLine("store hit", "store", "report", "argv", command(i)(nil)) // the hit rate (#698)
		more, problem := Parse(parse, b)
		if problem != "" {
			return nil, nil, problem
		}
		maps.Copy(set, more)
	}
	return set, run, ""
}

// partsOf is listingMut's listing of funcs, split by p into n parts. The
// listing is the mutator's restricted one (its whole package, or a diff
// run's changed lines): in diff mode it lists every mutant of funcs, more
// than the run, so an extra checksum only skips a mutant the run would not
// run anyway (#1042, #1102).
func partsOf(l, listingMut lang.Language, p lang.Partitioner, c runner.Config, root, pkg string, files map[string]string, funcs []string, n int) (listingBytes []byte, parts []map[string]string, problem string) {
	listingBytes, problem = Report(l, listingMut, c, root, pkg, files, funcs)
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
// fingerprint, from an older helper's (#1099).
func helperArgv(mutator lang.Language, po lang.PassOner, cov lang.CoverageMap, pkg string, funcs []string) []string {
	argv, _ := mutator.Mutation(pkg, funcs)
	suffix := "pass-one helper"
	suffix += " " + po.PassOneFingerprint()
	// A planned run's report is apart from a listing run's (#1094).
	if cov.Units != nil {
		suffix += " planned"
	}
	return append(argv, suffix)
}

// helperSet runs the pass-one helper's run of pl over funcs, mutator's
// mutants, and reads its report b into set (#1090).
func helperSet(l lang.Language, po lang.PassOner, mutator lang.Language, c runner.Config, parse func([]byte) ([]lang.Mutant, error), root, pkg string, files map[string]string, funcs []string, pre, listingBytes []byte, pl helperRun) (set map[lang.Mutant]bool, b []byte, problem string) {
	por, problem := helperRunOf(l, c, root, pkg, files, pre, listingBytes, pl)
	if problem != "" {
		return nil, nil, problem
	}
	h := po.PassOneFor(por)
	start := time.Now()
	b, problem = Report(l, h, c, root, pkg, files, funcs)
	ms := time.Since(start).Milliseconds()
	if problem == "" {
		logPassOneStats(po, b, c, pkg, ms)
		b, problem = resolved(l, mutator, c, root, pkg, files, funcs, b, pre)
	}
	if problem != "" {
		return nil, nil, problem
	}
	set, problem = Parse(parse, b)
	return set, b, problem
}

// helperRunOf is the pass-one helper's run of pl, with pre the preamble's
// file and listingBytes the listing of the mutants it runs (#1090, #1102).
func helperRunOf(l lang.Language, c runner.Config, root, pkg string, files map[string]string, pre, listingBytes []byte, pl helperRun) (lang.PassOneRun, string) {
	t0, _, _ := l.(lang.Preparer).Times(pre) // the tests' timed run, as planned's base (#1075)
	por := lang.PassOneRun{Listing: listingBytes, Checked: true, Limit: runner.Limit(t0)}
	if pl.selected {
		por.Tests, por.Limit = pl.tests, pl.limit
	}
	// Core applies the listed mutants' diffs (#1137); Parts read the listing
	// already, so it parses.
	listed, _ := l.ParseMutation(listingBytes)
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
		por.Mutants, problem = passOneMutants(l, c, root, files, pkg, listed, pl.cov, por.Tests)
		if problem != "" {
			return lang.PassOneRun{}, problem
		}
		por.Listing = nil
	}
	return por, ""
}

// logPassOneStats logs a pass-one helper report b's per-package counts, each
// mutant its type check removed and each mutant that fell back to a build of
// its own with the fallback's kind (#1092, #1118, #1119, #1165); ms is the
// run's wall time. It returns the stats it logged.
func logPassOneStats(po lang.PassOner, b []byte, c runner.Config, pkg string, ms int64) lang.PassOneStats {
	s := po.PassOneStats(b)
	c.LogLine("pass 1 stats", "package", pkg, "ms", ms, "reruns", s.Reruns, "ownBuilds", s.OwnBuilds, "wholeFallback", s.WholeFallback, "typeCheckRemoved", s.TypeCheckRemoved, "typeCheckMs", s.TypeCheckMs, "typeCheckProblem", s.TypeCheckProblem, "vetViews", s.VetViews, "vetMs", s.VetMs, "vetFindings", s.VetFindings)
	if s.WholeFallback {
		c.LogLine("pass 1 whole fallback", "package", pkg, "output", strings.Join(s.WholeFallbackOutput, "\n"))
	}
	for _, m := range s.TypeCheckRemovedMutants {
		c.LogLine("pass 1 type-check removed", "package", pkg, "file", m.File, "line", m.Line, "mutator", m.Mutator, "id", m.ID)
	}
	for _, m := range s.OwnBuildMutants {
		c.LogLine("pass 1 own build", "package", pkg, "file", m.File, "line", m.Line, "mutator", m.Mutator, "id", m.ID, "kind", m.Kind)
	}
	return s
}

// preambled runs the preamble of mutatorFor's run of the first shard to run,
// once before the runs (#974), when l is a lang.Preparer and some shard
// runs (a listing runs no test): pre is the preamble's file, which
// l.Planned turns a run's argv, or a rerun's, into one after it, and
// preamble is its wall time, its tests' timed run and its own time for the
// pass 1 run line (#1075). Otherwise
// pre is nil.
func preambled(l lang.Language, mutatorFor func(funcs []string) lang.Language, c runner.Config, root, pkg string, files map[string]string, shards [][]string, run []int) (pre []byte, preamble []any, problem string) {
	p, ok := l.(lang.Preparer)
	if !ok || len(run) == 0 {
		return nil, nil, ""
	}
	funcs := shards[run[0]]
	mutator := mutatorFor(funcs)
	if _, listed := mutator.(listing); listed {
		return nil, nil, ""
	}
	argv, _ := mutator.Mutation(pkg, funcs)
	preArgv, file := p.Preamble(argv)
	start := time.Now()
	b, problem := Report(l, rerunning{mutator, preArgv, file}, c, root, pkg, files, funcs)
	if problem != "" {
		return nil, nil, problem
	}
	ms := time.Since(start).Milliseconds()
	timed, own, err := p.Times(b)
	if err != nil {
		return nil, nil, "todd could not read the mutation preamble (" + err.Error() + ")"
	}
	return b, []any{"preamble ms", ms, "preamble timed ms", timed.Milliseconds(), "preamble own ms", own.Milliseconds()}, ""
}

// planned is l's plan of a mutation run's argv when l is a lang.Planner
// (#400): a rerun alone (run.Mutant) and, after a preamble (run.Prepared),
// prepared at the limit core computes by Q84's rule of the preamble's timed
// run (#1136). Otherwise the argv runs unchanged, so mutation composes
// neither across the lang boundary.
func planned(l lang.Language, argv []string, run lang.MutationRun) []string {
	if p, ok := l.(lang.Preparer); ok && run.Prepared != nil {
		timed, _, _ := p.Times(run.Prepared) // validated by preambled
		run.Limit = runner.Limit(timed)
	}
	if pl, ok := l.(lang.Planner); ok {
		return pl.Planned(argv, run)
	}
	return argv
}

// A mutator whose run needs files of its own beside the project — a helper
// program and its inputs — implements filesMutation; Report writes them into
// the shadow before the run (#1090). Today's mutators carry none.
type filesMutation interface {
	MutationFiles(pkg string, funcs []string) map[string][]byte
}

// A mutator that writes progress lines as it runs, one JSON object each,
// names their file in the shadow (#1344); Report logs them after the run,
// whether it ended or was cut off.
type progressMutation interface {
	ProgressFile() string
}

// logProgress logs each JSON line of the file at path as a "pass 1 progress"
// line of pkg, with the line's fields, up to the end of the file or a line
// cut off midway; a missing file logs none.
func logProgress(c runner.Config, pkg, path string) {
	b, _ := os.ReadFile(path)
	d := json.NewDecoder(strings.NewReader(string(b)))
	for {
		var rec map[string]any
		if d.Decode(&rec) != nil {
			return
		}
		args := []any{"package", pkg}
		for _, k := range slices.Sorted(maps.Keys(rec)) {
			args = append(args, k, rec[k])
		}
		c.LogLine("pass 1 progress", args...)
	}
}

// Report is the report of Set's tool run: mutator's mutation run in a
// shadow copy without l's vendor folder (a wrapper hides it). A mutator that
// carries files of its own (filesMutation) has them written into the shadow
// too; a write that fails surfaces as the run's own failure below.
func Report(l, mutator lang.Language, c runner.Config, root, pkg string, files map[string]string, funcs []string) ([]byte, string) {
	shadow, problem := runner.ShadowWith(root, files, runner.VendorOf(l)...)
	if problem != "" {
		return nil, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	argv, report := mutator.Mutation(pkg, funcs)
	if fm, ok := mutator.(filesMutation); ok {
		_ = runner.WriteFiles(shadow, fm.MutationFiles(pkg, funcs))
	}
	path := filepath.Join(shadow, report)
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, "todd could not clear the mutation report (" + err.Error() + ")"
	}
	// The tool has no limit of its own for the whole run: stop it at the limit.
	_, stderr, exit, timedOut, err := c.RunWithinStderr(shadow, c.MutationTimeout, argv)
	if pm, ok := mutator.(progressMutation); ok {
		logProgress(c, pkg, filepath.Join(shadow, pm.ProgressFile()))
	}
	var failed runner.ErrTestCommand
	switch {
	case timedOut:
		return nil, "the mutation run took longer than TODD_MUTATION_TIMEOUT (" + c.MutationTimeout.String() + ")"
	case errors.As(err, &failed):
		return nil, fmt.Sprintf("the mutation tool failed (exit %d): %s", failed.Exit, failed.Stderr)
	case err != nil:
		return nil, "todd could not run the mutation tool (" + err.Error() + "): check TODD_EXEC and that Docker or the toolchain runs"
	case exit != 0:
		return nil, fmt.Sprintf("the mutation tool failed (exit %d): %s", exit, stderr)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, "todd could not read the mutation report (" + err.Error() + ")"
	}
	return b, ""
}

// resolved is report b of mutator's run with each unconfirmed mutant rerun
// alone, prepared (#974), under Q77's lock, and judged by its rerun
// (#754), when l is a lang.Resolver. A report that does not read stays b:
// Parse names it.
func resolved(l, mutator lang.Language, c runner.Config, root, pkg string, files map[string]string, funcs []string, b []byte, pre []byte) ([]byte, string) {
	r, ok := l.(lang.Resolver)
	if !ok {
		return b, ""
	}
	ms, err := r.ParseUnconfirmed(b)
	if err != nil {
		return b, ""
	}
	argv, report := mutator.Mutation(pkg, funcs)
	reruns := map[string][]byte{}
	runner.Alone.Lock()
	defer runner.Alone.Unlock()
	for _, m := range ms {
		rb, problem := Report(l, rerunning{mutator, planned(l, argv, lang.MutationRun{Mutant: m.ID, Prepared: pre}), report}, c, root, pkg, files, funcs)
		if problem != "" {
			return nil, problem
		}
		reruns[m.ID] = rb
		isM := func(x lang.Mutant) bool { return x.ID == m.ID }
		survived, _ := l.ParseSurvivors(rb) // errored alone: an error, neither
		killed, _ := l.ParseMutation(rb)
		s, k := slices.ContainsFunc(survived, isM), slices.ContainsFunc(killed, isM)
		c.LogLine("pass 1 rerun", "file", m.File, "line", m.Line, "mutator", m.Mutator, "id", m.ID, "detected", !s, "timed out", !s && !k)
	}
	out, err := r.Resolve(b, reruns)
	if err != nil {
		return nil, "todd could not resolve the unconfirmed mutants (" + err.Error() + ")"
	}
	return out, ""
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
			c.LogLine("pass 1 mutant", "file", m.File, "line", m.Line, "mutator", m.Mutator, "id", m.ID, "outcome", outcome)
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

// SurvivorsBy is SurvivorsWith with s's choice of tests for pass one's
// runs (#1362), PassOneBy's.
func SurvivorsBy(l lang.Language, s Selection, c runner.Config, root string, files, mutated map[string]string, targets map[string]cycle.Target, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	left, problem := PassOneBy(targets, l, s, c, root, mutated, keep)
	if problem != "" {
		return nil, problem
	}
	return PassTwo(left, l, c, root, files)
}

// SurvivorsWith are the mutants of targets (package dir -> functions) on
// lines keep accepts that no test detects, with files (path -> content) in
// place: first each package's own tests, in mutator's mutation run with
// mutated set (files and what the run needs), then the tests that ran
// their lines, with l. mutator may wrap l for that run only (diff mode,
// the test selection); it hides l's optional interfaces, so pass 2 runs l
// (Q80).
func SurvivorsWith(l, mutator lang.Language, c runner.Config, root string, files, mutated map[string]string, targets map[string]cycle.Target, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	left, problem := PassOne(targets, l, mutator, c, root, mutated, keep)
	if problem != "" {
		return nil, problem
	}
	return PassTwo(left, l, c, root, files)
}

// PassTwo keeps the mutants of pass one's survivors left that the
// project's tests do not detect either (SurvivingAllTests), with files in
// place.
func PassTwo(left []lang.Mutant, l lang.Language, c runner.Config, root string, files map[string]string) ([]lang.Mutant, string) {
	left, problem := SurvivingAllTests(l, c, root, files, left)
	if problem != "" {
		return nil, "the second mutation pass failed, which should not happen as the runs before it worked: " + problem
	}
	return left, ""
}

// PassOne are the mutants of targets (package dir -> functions) on lines
// keep accepts that each package's own tests do not detect, in mutator's
// mutation run for l with mutated set (files and what the run needs). A
// package whose run selects no test runs none: its mutants are listed, and
// all survive (#1236).
func PassOne(targets map[string]cycle.Target, l, mutator lang.Language, c runner.Config, root string, mutated map[string]string, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	return passOneOf(targets, keep, func(pkg string, names []string) (map[lang.Mutant]bool, string) {
		run, parse := mutator, mutator.ParseSurvivors
		if picked, none := selectsNone(mutator, pkg, names); none {
			listing, _, _, _ := passOneSetup(l, picked, pkg, names)
			run, parse = listing, l.ParseMutation // no test runs, so none detects one: the listed mutants survive (#1236)
		}
		return Set(l, run, c, parse, root, pkg, mutated, names)
	})
}

// PassOneBy is PassOne with s's choice of tests for each package's run
// (#1362). A package whose choice runs no test runs none: its mutants are
// listed with s's language's listing, and all survive (#1236).
func PassOneBy(targets map[string]cycle.Target, l lang.Language, s Selection, c runner.Config, root string, mutated map[string]string, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	return passOneOf(targets, keep, func(pkg string, names []string) (map[lang.Mutant]bool, string) {
		names = slices.Sorted(slices.Values(names)) // SetBy's order, so For chooses once
		if !s.choosesNone(pkg, names) {
			return SetBy(l, s, c, s.l.ParseSurvivors, root, pkg, mutated, names)
		}
		ls := s.listing(l)
		return setOf(l, func([]string) lang.Language { return ls }, func() helperRun { return helperRun{listing: ls} }, c, l.ParseMutation, root, pkg, mutated, names)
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
		return lm.Listing()
	}
	return listing{l}
}

// passOneOf is PassOne with set's mutants of each package's functions
// (nil: every function).
func passOneOf(targets map[string]cycle.Target, keep func(lang.Mutant) bool, set func(pkg string, names []string) (map[lang.Mutant]bool, string)) ([]lang.Mutant, string) {
	var left []lang.Mutant
	for pkg, t := range targets {
		names := t.Funcs
		if t.Whole {
			names = nil
		}
		set, problem := set(pkg, names)
		if problem != "" {
			return nil, problem
		}
		for m := range set {
			if keep(m) {
				left = append(left, m)
			}
		}
	}
	return left, ""
}

// selectsNone is mutator resolved for package pkg's funcs, and whether its
// run selects no test (#1236). It asks for no listing: a diff mode may have
// none (PHP, roborev 773).
func selectsNone(mutator lang.Language, pkg string, funcs []string) (lang.Language, bool) {
	picked := mutator
	if pk, ok := mutator.(picking); ok {
		picked = pk.resolve(pkg, funcs)
	}
	sr, ok := picked.(selectedRun)
	if !ok {
		return picked, false
	}
	tests, _ := sr.SelectedRun()
	return picked, len(tests) == 0
}

// SurvivingAllTests keeps the mutants that the project's tests do not
// detect either, with files (path -> content) in place and each mutant
// applied to its file. Mutation runs only the tests of the mutated package;
// tests elsewhere, e.g. of a binary they build, may detect a mutant (#118).
// Each mutant meets only the tests that ran its statement, or a line
// standing for it (Q102, Q105); a statement no test ran survives without a
// run. At most GOMAXPROCS runs at a time (default: one per CPU).
func SurvivingAllTests(l lang.Language, c runner.Config, root string, files map[string]string, mutants []lang.Mutant) ([]lang.Mutant, string) {
	left, _, problem := DetectedBy(l, c, root, files, mutants)
	return left, problem
}

// DetectedBy is SurvivingAllTests with the unit that detected each
// detected mutant, where one can be told (#549).
func DetectedBy(l lang.Language, c runner.Config, root string, files map[string]string, mutants []lang.Mutant) ([]lang.Mutant, map[lang.Mutant]lang.UnitID, string) {
	cov, problem := runner.UnitsMap(l, c, root, files)
	if problem != "" {
		return nil, nil, problem
	}
	return DetectedIn(l, c, root, files, mutants, cov)
}

// DetectedIn is DetectedBy with the coverage map cov: each mutant meets
// only the units of cov that ran its statement, less those the detection
// map (#658, Q94) records as not detecting it under the same production
// code and test id. A mutant that survives a run records every unit that
// ran it; a run that detects it or times out records nothing. A
// confirmation run (Q89) reads nothing.
func DetectedIn(l lang.Language, c runner.Config, root string, files map[string]string, mutants []lang.Mutant, cov lang.CoverageMap) ([]lang.Mutant, map[lang.Mutant]lang.UnitID, string) {
	ider, ok := l.(testIDer)
	test := func(path string) bool { return l.Classify(path) == lang.Test }
	oc := c.Outcomes.Start(c).Production(test)
	if !ok || oc == nil {
		return detectedIn(l, c, root, files, mutants, func(int) lang.CoverageMap { return cov })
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
		if b, ok := oc.Report(production, command(m)); ok && !c.Confirm {
			c.LogLine("store hit", "store", "map pass two", "file", m.File, "mutant", m.ID)
			_ = json.Unmarshal(b, &ids) // a report todd wrote: a list of strings
		}
		for _, id := range ids {
			undetected[i][id] = true
		}
		covs[i] = cov
		covs[i].Units = slices.DeleteFunc(slices.Clone(cov.Units), func(u lang.Unit) bool { return undetected[i][idOf(u)] })
	}
	left, by, fulls, problem := detectedPlanned(l, c, root, files, mutants, func(i int) lang.CoverageMap { return covs[i] })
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
func detectedIn(l lang.Language, c runner.Config, root string, files map[string]string, mutants []lang.Mutant, covOf func(int) lang.CoverageMap) ([]lang.Mutant, map[lang.Mutant]lang.UnitID, string) {
	left, by, _, problem := detectedPlanned(l, c, root, files, mutants, covOf)
	return left, by, problem
}

// detectedPlanned is detectedIn with each mutant's full plan: the units
// that met it, the killer's hint aside (#920).
func detectedPlanned(l lang.Language, c runner.Config, root string, files map[string]string, mutants []lang.Mutant, covOf func(int) lang.CoverageMap) ([]lang.Mutant, map[lang.Mutant]lang.UnitID, []covcache.Plan, string) {
	c.FirstFailure = true                 // a mutant's run only asks whether any test fails (Q80)
	killers := covcache.LoadKillers(root) // the unit that last detected each mutant (#230, Q68)
	// before the runs: parses are not safe for parallel use; fulls without
	// the hint: what a check runs before it knows a killer (#349)
	plans, fulls, dropped, problem := plansOf(l, c, root, files, mutants, covOf, killers)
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
		survives[i], detected[i], problems[i] = runMutant(l, c, root, files, mutants[i], p, fulls[i])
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
			c.LogLine("pass 2 mutant", "file", m.File, "line", m.Line, "mutator", m.Mutator, "id", m.ID, "units", len(fulls[i].Among), "survived", survives[i], "package", detected[i][0], "test", detected[i][1], "ms", took[i].Milliseconds())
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
	_ = covcache.SaveKillers(root, killers) // a lost store costs runs, never a verdict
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
func storedTiers(l lang.Language, c runner.Config, set map[string]string, units []lang.Unit) (outcomes.Outcome, bool) {
	fast, slow := tiers(units)
	if len(fast) == 0 || len(slow) == 0 {
		return runner.StoredUnits(l, c, set, units)
	}
	if o, ok := runner.StoredUnits(l, c, set, fast); o.Result != lang.Green { // a miss has no result
		return o, ok
	}
	return runner.StoredUnits(l, c, set, slow)
}

// runMutant runs mutant m on files as plan p says; full is p without the
// hint. It says whether m survived and the unit that detected it, where
// one can be told.
func runMutant(l lang.Language, c runner.Config, root string, files map[string]string, m lang.Mutant, p, full covcache.Plan) (survived bool, detector lang.UnitID, problem string) {
	mutated, problem := applied(root, files, m)
	if problem != "" {
		return false, lang.UnitID{}, problem
	}
	set := maps.Clone(files)
	set[filepath.Clean(m.File)] = mutated
	if p.Alone != nil {
		if o, ok := storedTiers(l, c, set, full.Rest); ok { // all its units, stored before the hint
			return o.Result == lang.Green, covcache.FirstFailed(full.Among, o.Units), ""
		}
		o, problem := runner.UnitsOutcome(l, runner.UnitsLimit(c, p.Alone), root, set, p.Alone)
		if Detected(o.Result, o.Cause) { // a problem leaves no result
			return false, covcache.FirstFailed(p.Alone, o.Units), problem
		}
	}
	// The units of packages under 30 s run first; a slower package's run
	// only for a mutant they leave alive (#1291).
	if fast, slow := tiers(p.Rest); len(fast) > 0 && len(slow) > 0 {
		o, problem := runner.UnitsOutcome(l, runner.UnitsLimit(c, fast), root, set, fast)
		detected := Detected(o.Result, o.Cause)
		c.LogLine("pass 2 tiers", "file", m.File, "line", m.Line, "id", m.ID, "fast", len(fast), "slow", len(slow), "slow ran", !detected)
		if detected {
			return false, covcache.FirstFailed(p.Among, o.Units), problem
		}
		p.Rest = slow
	}
	o, problem := runner.UnitsOutcome(l, runner.UnitsLimit(c, p.Rest), root, set, p.Rest)
	return !Detected(o.Result, o.Cause), covcache.FirstFailed(p.Among, o.Units), problem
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
func MutantResult(problems []string, i int, l lang.Language, c runner.Config, root string, set map[string]string, units func(lang.Mutant) []lang.Unit, m lang.Mutant) lang.Result {
	if c.Outcomes != nil && c.Outcomes.Root != root {
		c.Outcomes = nil // the store keys a run by the check's root: another root's tree is no key of it (#1295)
	}
	oc := c.Outcomes.Start(c)
	command := runner.UnitsOutcomeCommand(l, c, units(m))
	if o, ok := oc.Get(set, command); ok && !c.Confirm {
		c.LogLine("store hit", "store", "mutant", "file", m.File, "mutant", m.ID)
		return o.Result
	}
	r, cause, results, problem := c.Rerun(func() (lang.Result, string, map[lang.UnitID]bool, string) {
		return runner.UnitsRun(l, c, root, set, units(m))
	})
	o := outcomes.Outcome{Result: r, Cause: cause, Units: results}
	oc.Put(set, command, o)
	problems[i] = problem
	if !Detected(o.Result, o.Cause) {
		return lang.Green
	}
	return r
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
	cov   lang.CoverageMap // the map tests were chosen from (#1094), if any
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

// selectedRun is a mutator that runs each mutant against only some tests under a
// limit it carries (#497, #1066); the pass-one helper puts the same tests and
// limit on every plan entry. A mutator without it runs all the package's tests
// at Plan's limit from t0.
type selectedRun interface {
	SelectedRun() (tests []string, limit time.Duration)
}

// picking is a mutator that picks a concrete mutator for a package's funcs
// (selecting, #497); Set resolves it before asking the picked mutator for the
// helper's listing and selected run.
type picking interface {
	resolve(pkg string, funcs []string) lang.Language
}

var (
	_ listingMutator = running{}
	_ selectedRun    = running{}
	_ picking        = selecting{}
)

// SelectedRun is the tests and limit the running wrapper carries (#497, #1066).
func (l running) SelectedRun() ([]string, time.Duration) {
	return l.tests, l.limit
}

// coveredRun is a mutator that carries the coverage map it chose its tests
// from (#1094): pass one plans each mutant against its own covering tests.
type coveredRun interface {
	CoverageMap() lang.CoverageMap
}

// CoverageMap is the map the running wrapper's tests were chosen from (#1094).
func (l running) CoverageMap() lang.CoverageMap {
	return l.cov
}

// Listing lists through the mutator running wraps: its diff listing when it
// lists one (#1102), else l's whole package.
func (l running) Listing() lang.Language {
	if lm, ok := l.Language.(listingMutator); ok {
		return lm.Listing()
	}
	return listing{l.Language}
}

// resolve is the mutator selecting picks for the package's funcs (#497).
func (s selecting) resolve(pkg string, funcs []string) lang.Language {
	return s.pick(pkg, funcs)
}

// passOneSetup is what the pass-one helper runs for mutator (#1102): the listing
// mutator whose report lists exactly the run's mutants — l's whole package, or a
// diff-mode run's changed lines in its base repo — and, when the mutator selects
// tests, the tests and the limit to run each mutant under (selected true). A
// selecting mutator is resolved to the mutator it picks for pkg's funcs first.
func passOneSetup(l, mutator lang.Language, pkg string, funcs []string) (listingMut lang.Language, tests []string, limit time.Duration, selected bool) {
	picked := pickedFor(mutator, pkg, funcs)
	listingMut = listing{l}
	if lm, ok := picked.(listingMutator); ok {
		listingMut = lm.Listing()
	}
	if sr, ok := picked.(selectedRun); ok {
		tests, limit = sr.SelectedRun()
		selected = true
	}
	return listingMut, tests, limit, selected
}

// pickedFor is the mutator that runs pkg's funcs: a selecting mutator's pick,
// else mutator itself.
func pickedFor(mutator lang.Language, pkg string, funcs []string) lang.Language {
	if pk, ok := mutator.(picking); ok {
		return pk.resolve(pkg, funcs)
	}
	return mutator
}

// Detected says whether a run with a mutant in place, of result r and
// cause, detected it (CONTEXT.md): it is not green, unless no test ran in
// it (#707), as when the tests chosen for it are gone after a cut.
func Detected(r lang.Result, cause string) bool {
	return r != lang.Green && cause != "zero-tests"
}
