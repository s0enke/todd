package mutation

import (
	"os"
	"path/filepath"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// testless says whether package dir pkg provably has no test that a run of it
// with l can run (#2130). Three conditions must hold: the tree of the run has
// a map without a unit of pkg, that tree has no test file in pkg, and the
// language runs only the tests of the package itself. If the dir cannot be
// read, it is false. A test file counts by its name, also if a build
// constraint leaves it out. l is the adapter itself: a wrapper hides that it
// is a lang.CrossTester.
func (s Selection) testless(l lang.Language, pkg string) bool {
	if _, crosses := l.(lang.CrossTester); crosses || s.noMap != "" {
		return false
	}
	runs := runsIn(s.cov, pkg, l)
	for _, u := range s.cov.Units {
		if runs(u.Package) {
			return false
		}
	}
	entries, err := os.ReadDir(filepath.Join(s.root, pkg))
	if err != nil {
		return false
	}
	for _, e := range entries {
		f := filepath.Join(pkg, e.Name())
		if l.Classify(f) == lang.Test && s.files[f] != runner.Removed {
			return false
		}
	}
	for f, content := range s.files {
		if filepath.Dir(f) == pkg && l.Classify(f) == lang.Test && content != runner.Removed {
			return false
		}
	}
	return true
}

// checker is l's pass-one helper if pass one only checks the mutants of
// package pkg (#2130): the helper is on and pkg is testless.
func (s Selection) checker(l lang.Language, c runner.Config, pkg string) (lang.PassOner, bool) {
	po, ok := l.(lang.PassOner)
	return po, ok && c.PassOne && s.testless(l, pkg)
}

// setByCheck is the set of the survivors of funcs of package pkg, which has
// no test (#2130): the mutants of s's listing that compile, by the type check
// of po's helper. No mutant is built and no test runs. told is false if the
// check cannot tell which mutants compile; the package then needs a run. A
// stored report needs neither the listing nor the helper. Its key leaves out
// only the files that are test code by their raw kind, which neither of them
// reads; testless is asked again on each check. The detection map also leaves
// out the code of test-only packages, because its answers hold test ids that
// cover this code (testOnlyShapes); this report has no such ids, and the type
// check can read this code (Q104).
func setByCheck(vcs vcs.VCS, l lang.Language, po lang.PassOner, s Selection, c runner.Config, root, pkg string, files map[string]string, funcs []string) (set map[lang.Mutant]bool, told bool, problem string) {
	ls := s.listing(l)
	raw := l
	if t, ok := l.(lang.TestPackager); ok {
		raw = t.WithTestPackages(nil)
	}
	argv, _ := ls.Mutation(pkg, funcs)
	logRun := func(stored int) {
		c.Emit(domainevent.PassOneRunPlanned{Package: pkg, Shards: 1, Stored: stored, Whole: funcs == nil, Path: "listing"})
	}
	run := func(testrun.ReportQ) testrun.ReportA {
		logRun(0)
		b, problem := checked(vcs, l, po, ls, c, root, pkg, files, funcs)
		return testrun.ReportA{{Bytes: b, Problem: problem}}
	}
	parse := once(s.l.ParseSurvivors)
	a := runner.Reports(vcs, c, run).Report(testrun.ReportQ{
		Root:  root,
		Files: files,
		View:  &testrun.View{Without: func(path string) bool { return raw.Classify(path) == lang.Test }},
		Runs:  []testrun.MutationRun{testrun.CheckRun{Argv: argv, Fingerprint: po.PassOneFingerprint()}},
		Keep:  readBy(parse),
	})[0]
	if a.Stored {
		logRun(1)
	}
	if a.Problem != "" {
		return nil, false, a.Problem
	}
	if set, problem = Parse(parse, a.Bytes); problem != "" {
		return nil, false, problem
	}
	return set, po.PassOneStats(a.Bytes).TypeCheckProblem == "", ""
}

// readBy is the rule that only a report that parse reads is stored (Q74).
func readBy(parse func([]byte) ([]lang.Mutant, error)) func(report []byte) bool {
	return func(report []byte) bool {
		_, problem := Parse(parse, report)
		return problem == ""
	}
}

// checked is the report of po's helper on the mutants that ls lists, which it
// only type-checks.
func checked(vcs vcs.VCS, l lang.Language, po lang.PassOner, ls lang.Language, c runner.Config, root, pkg string, files map[string]string, funcs []string) ([]byte, string) {
	listed, problem := Report(vcs, l, ls, c, root, pkg, files, funcs)
	if problem != "" {
		return nil, problem
	}
	por, problem := helperRunOf(vcs, l, c, root, pkg, files, listed, helperRun{})
	if problem != "" {
		return nil, problem
	}
	por.CheckOnly = true
	start := time.Now()
	b, problem := Report(vcs, l, po.PassOneFor(por), c, root, pkg, files, funcs)
	if problem == "" {
		logPassOneStats(po, b, c, pkg, time.Since(start).Milliseconds())
	}
	return b, problem
}
