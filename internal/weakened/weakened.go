// Package weakened judges a test edit after which the tests are red (Q71):
// which mutants the tests it changed caught before it that no passing test
// catches after it.
package weakened

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// Of: for a test edit after which the tests are red (after), the tests
// it changed that passed before and still pass (touched, #352) and the
// confirmed lost mutants they
// caught before that no passing test catches after it (Q71).
func Of(l lang.Language, c runner.Config, root, file, content string, after judge.State) (touched []string, confirmed []lang.Mutant, problem string) {
	touched, _, confirmed, problem = OfLost(base.MapsFor, base.Kept, git.Adapter{}, l, c, root, file, content, after)
	return touched, confirmed, problem
}

// OfLost is Of with the lost candidates before confirmation (gone) as well as
// the confirmed ones: the mutants the changed tests caught before that no
// passing test catches after the edit, and, of those, the ones a run alone
// repeats the catch of (Q89, #549). Only the code the changed tests ran before
// is mutated (#298); after it, a mutant meets the passing tests that ran its
// line.
func OfLost(mapsfor base.MapsBuilder, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, after judge.State) (touched []string, gone []lang.Mutant, confirmed []lang.Mutant, problem string) {
	now, changed, helpers, maybe := maybeChanged(root, file, l, content, after)
	if !maybe {
		return nil, nil, nil, ""
	}
	before, timedOut, problem := runwire.CoverageMap(vcs, l, c, root, nil)
	if problem != "" && !timedOut { // a run of it would only time out again
		// After is red: the edit fixed a failed build, whose tests caught no mutant (#527).
		if prev, _ := result.State(kept, vcs, l, c, root, nil, false); prev.Cause == "compile-error" {
			return nil, nil, nil, ""
		}
	}
	pkg, units, touched := touchedUnits(before, file, helpers, changed, now, after, touched)
	if len(touched) == 0 {
		return nil, nil, nil, problem
	}
	problem, candidates := candidateMutants(vcs, l, root, before, file, content, pkg, touched, problem, c, units)
	files, problem, run, covering, gone, first, packages := coveringRuns(mapsfor, vcs, file, content, problem, l, c, root, candidates, gone, units, after)
	if problem != "" {
		return touched, nil, nil, problem
	}
	var missed []lang.Mutant
	for i, m := range run {
		if !first[i] {
			missed = append(missed, m)
		}
	}
	is, problem := mutation.Caught(vcs, l, c, packages, root, files, missed, func(m lang.Mutant) []lang.Unit { return covering[m] })
	if problem != "" {
		return touched, nil, nil, problem
	}
	for i, m := range missed {
		if !is[i] {
			gone = append(gone, m)
		}
	}
	// Each lost mutant's catch before the edit counts only once a run alone
	// repeats it (#549, Q89): under load a test can fail by chance.
	confirmed, confirming := mutation.ConfirmLost(vcs, l, c, root, nil, gone, func(lang.Mutant) []lang.Unit { return units })
	return touched, gone, confirmed, cmp.Or(problem, confirming)
}

// maybeChanged parses the tests before and after the edit and reports the tests
// after it (now), the changed test names (changed), the lines of the changed
// helpers (#224), and whether the edit could have a run before it (maybe): a
// changed test that still passes, a deleted test, or a changed helper.
func maybeChanged(root string, file string, l lang.Language, content string, after judge.State) (map[string]string, []string, map[int]bool, bool) {
	old, _ := os.ReadFile(filepath.Join(root, file)) // a new file: no old tests
	was, _ := l.Tests(old)
	now, _ := l.Tests([]byte(content)) // parses: its tests ran
	var changed []string
	for name, src := range was {
		if now[name] != src {
			changed = append(changed, name)
		}
	}
	// A changed helper (a function, not a test) changes every test that ran
	// it (#224): its lines in the file before the edit.
	helpers := map[int]bool{}
	oldShape, _ := l.Shape(old) // a new file: no helpers
	newShape, _ := l.Shape([]byte(content))
	for name, f := range oldShape.Funcs {
		if _, test := was[name]; !test && newShape.Funcs[name].Body != f.Body {
			for line := f.From; line <= f.To; line++ {
				helpers[line] = true
			}
		}
	}
	// A changed test passes after (in some package) or is deleted, or a
	// helper changed: no run before that.
	maybe := len(helpers) > 0
	for u, ok := range after.Units {
		maybe = maybe || ok && slices.Contains(changed, u[1])
	}
	for _, name := range changed {
		_, kept := now[name]
		maybe = maybe || !kept
	}
	return now, changed, helpers, maybe
}

// touchedUnits names the package of file, adds the tests that reached a changed
// helper (covcache.Reaching, #224), and returns the changed tests that
// passed before and still pass or were deleted (touched) with their units:
// a test that failed before caught no mutant (Q71, #352).
func touchedUnits(before lang.CoverageMap, file string, helpers map[int]bool, changed []string, now map[string]string, after judge.State, touched []string) (string, []lang.Unit, []string) {
	var pkg string
	for p, dir := range before.Packages {
		if dir == filepath.ToSlash(filepath.Dir(file)) {
			pkg = p
		}
	}
	for _, name := range covermap.Reaching(before.Units, pkg, file, helpers) {
		if !slices.Contains(changed, name) {
			changed = append(changed, name)
		}
	}
	var units []lang.Unit
	for _, name := range changed {
		_, kept := now[name]
		// By top-level test: a test the map holds as its data sets (#156)
		// passed before if it ran and none of them failed.
		ran := slices.ContainsFunc(before.Units, func(u lang.Unit) bool { return u.Package == pkg && lang.TopTest(u.Test) == name })
		failed := slices.ContainsFunc(before.Units, func(u lang.Unit) bool { return u.Package == pkg && lang.TopTest(u.Test) == name && u.Failed })
		if ran && !failed && (after.Units[lang.UnitID{pkg, name}] || !kept) {
			touched = append(touched, name)
			units = append(units, lang.Unit{Package: pkg, Test: name})
		}
	}
	return pkg, units, touched
}

// candidateMutants lists the mutants on the lines the touched tests ran (#493)
// and the declarations they reach (#855), and keeps the ones the touched tests
// caught before the edit (candidates).
func candidateMutants(vcs vcs.VCS, l lang.Language, root string, before lang.CoverageMap, file string, content string, pkg string, touched []string, problem string, c runner.Config, units []lang.Unit) (string, []lang.Mutant) {
	targets, _ := testedit.RanTargets(l, root, before, file, content)
	ran := covermap.RanBy(before.Units, pkg, touched) // the code under inspection (#493)
	var mutants []lang.Mutant
	var dirs []string
	for dir, t := range targets {
		dirs = append(dirs, dir)
		var ms []lang.Mutant
		if problem == "" {
			ms, problem = mutation.List(vcs, l, c, root, nil, dir, t.Funcs)
		}
		for _, m := range ms {
			src, _ := os.ReadFile(filepath.Join(root, m.File)) // a production file: unreadable, it does not build either
			if ran[filepath.Clean(m.File)][mutation.AtStatement(l, src, m).Line] {
				mutants = append(mutants, m)
			}
		}
	}
	// And the declarations the touched tests reach (#855).
	decls, listing := mutation.DeclarationMutants(vcs, l, c, root, before, dirs, pkg, touched)
	mutants = append(mutants, decls...)
	problem = cmp.Or(problem, listing)
	var hit []bool
	if problem == "" {
		hit, problem = mutation.Caught(vcs, l, c, before.Packages, root, nil, mutants, func(lang.Mutant) []lang.Unit { return units })
	}
	var candidates []lang.Mutant
	for i, m := range mutants {
		if problem == "" && hit[i] {
			candidates = append(candidates, m)
		}
	}
	return problem, candidates
}

// coveringRuns groups the candidates by the passing tests covering their lines
// (#855): a candidate no passing test covers is lost without a run (gone); for
// the rest (run) it returns the covering tests (covering) and whether a
// still-passing touched test catches each first (#334), with the packages of
// the map after the edit (#1148).
func coveringRuns(mapsfor base.MapsBuilder, vcs vcs.VCS, file string, content string, problem string, l lang.Language, c runner.Config, root string, candidates []lang.Mutant, gone []lang.Mutant, units []lang.Unit, after judge.State) (map[string]string, string, []lang.Mutant, map[lang.Mutant][]lang.Unit, []lang.Mutant, []bool, map[string]string) {
	files := map[string]string{file: content}
	var cov lang.CoverageMap
	if problem == "" {
		cov, problem = testrun.UnitsMap(mapsfor.With(vcs).For(l, c), root, files)
	}
	passing := slices.DeleteFunc(slices.Clone(cov.Units), func(u lang.Unit) bool { return u.Failed }) // a red test catches no mutant
	lines := make([]lang.Line, len(candidates))                                                       // before the runs: parses are not safe for parallel use
	for i, m := range candidates {
		src, _ := os.ReadFile(filepath.Join(root, m.File)) // a production file: unreadable, it does not build either
		at := mutation.AtStatement(l, src, m)
		lines[i] = lang.Line{File: filepath.Clean(at.File), Line: at.Line}
	}
	// A declaration's line through the lines standing for it (Q102, #855);
	// any other line, as before, by the passing tests that ran it.
	covered, _, err := covermap.CoveringTests(lang.CoverageMap{Units: passing}, lines, runner.Standing(vcs, l, c, root, files))
	if err != nil {
		problem = cmp.Or(problem, "todd could not tell which lines stand for the declarations the touched tests reach ("+err.Error()+")")
	}
	var run []lang.Mutant
	covering := map[lang.Mutant][]lang.Unit{}
	for i, m := range candidates {
		covering[m] = covered[lines[i]]
		if len(covering[m]) == 0 {
			gone = append(gone, m) // no passing test ran its line: lost without a run
		} else {
			run = append(run, m)
		}
	}
	// The touched tests that still pass caught every candidate before: they
	// meet it first, its other covering tests only if they miss it (#334).
	var alive []lang.Unit
	for _, u := range units {
		if after.Units[lang.UnitID{u.Package, u.Test}] {
			alive = append(alive, u)
		}
	}
	first := make([]bool, len(run))
	if problem == "" && len(alive) > 0 { // none left: no units would run every test
		first, problem = mutation.Caught(vcs, l, c, cov.Packages, root, files, run, func(lang.Mutant) []lang.Unit { return alive })
	}
	return files, problem, run, covering, gone, first, cov.Packages
}
