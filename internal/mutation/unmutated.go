package mutation

import (
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// lacking are the units that the port is asked to run once more, as its
// answer a lacks a fact of them (#1903). units are those of a that a run of
// tests in package pkg runs. A unit lacks a fact if it failed or has no time
// or no CPU time. One that just ran is left out: another run gives no more.
// A test with no unit is asked for by its name. If every test runs (tests is
// nil) and there is no unit, pkg is asked for whole: a unit with no test
// name. Without a map no package is known, so there is nothing to ask for.
func lacking(a testrun.MapA, l lang.Language, pkg string, tests []string, units []lang.Unit) []lang.Unit {
	var more []lang.Unit
	for _, u := range units {
		ran := slices.ContainsFunc(a.Ran, func(r lang.Unit) bool { return r.Package == u.Package && r.Test == u.Test })
		if !ran && (u.Failed || u.Elapsed == 0 || u.CPU == 0) {
			more = append(more, u)
		}
	}
	if tests == nil && len(units) == 0 {
		tests = []string{""}
	}
	runs := runsIn(a.Map, pkg, l)
	for _, name := range tests {
		if slices.ContainsFunc(units, func(u lang.Unit) bool { return runsBy(u, name) }) {
			continue
		}
		for _, p := range slices.Sorted(maps.Keys(a.Map.Packages)) {
			if runs(p) {
				more = append(more, lang.Unit{Package: p, Test: name})
			}
		}
	}
	return more
}

// answered is what m's answer says of the tests that a mutant run of package
// pkg runs, on root with files set: tests by name, or every one if nil. With
// a pass, a time and a CPU time for each of them, they are checked, and Q84's
// rule on their times gives the limits (#1790, #1791). Otherwise un is zero
// and why says why the answer cannot stand for the prepare run, so the run
// goes through the wrapper; no green is assumed. A failure that no run of
// this tree gave does not count as a result: m is asked once more, to run
// that test and each one whose facts the answer lacks (#1903). A test can
// fail under coverage and pass plainly (#118), so plain, a plain run on the
// same tree, decides on the failed ones: not green is a problem; green gives
// no limit, as the times of a failed run can be too short.
func answered(plain func([]lang.Unit) (lang.Result, string), m testrun.Maps, l lang.Language, root string, files map[string]string, pkg string, tests []string) (un unmutated, why, problem string) {
	q := testrun.MapQ{Root: root, Files: files}
	a := m.Map(q)
	units, failed := unmutatedOf(a.Map, l, pkg, tests)
	if q.Also = lacking(a, l, pkg, tests, units); len(q.Also) > 0 {
		a = m.Map(q)
		units, failed = unmutatedOf(a.Map, l, pkg, tests)
	}
	if a.Problem != "" { // no map stops no run (#1326)
		return unmutated{}, "no map: " + a.Problem, ""
	}
	if len(failed) > 0 {
		r, problem := plain(failed)
		if problem == "" && r != lang.Green {
			problem = "todd: the tests of " + pkg + " fail unmutated"
		}
		if problem != "" {
			return unmutated{}, "", problem
		}
		return unmutated{}, "a test failed under coverage and passes plainly", ""
	}
	if len(units) == 0 {
		return unmutated{}, "no test of " + pkg + " in the answer", ""
	}
	for _, name := range tests {
		if !slices.ContainsFunc(units, func(u lang.Unit) bool { return runsBy(u, name) }) {
			return unmutated{}, "no result of " + name + " in the answer", ""
		}
	}
	limit := runner.UnitsLimit(runner.Config{}, units).UnitTimeout
	if limit == 0 {
		return unmutated{}, "a test has no time in the answer", ""
	}
	cpu := runner.CPULimit(units)
	if cpu == 0 {
		return unmutated{}, "a test has no CPU time in the answer", ""
	}
	return unmutated{checked: true, limit: limit, cpu: cpu}, "", ""
}

// runsBy says whether a run of the test name runs u: its own name, or its
// top-level test's.
func runsBy(u lang.Unit, name string) bool {
	return u.Test == name || lang.TopTest(u.Test) == name
}

// unmutatedOf is unmutatedIn, of only the units that tests name unless nil.
func unmutatedOf(cov lang.CoverageMap, l lang.Language, pkg string, tests []string) (units, failed []lang.Unit) {
	units, failed = unmutatedIn(cov, l, pkg)
	if tests == nil {
		return units, failed
	}
	other := func(u lang.Unit) bool {
		return !slices.ContainsFunc(tests, func(name string) bool { return runsBy(u, name) })
	}
	return slices.DeleteFunc(units, other), slices.DeleteFunc(failed, other)
}

// unmutatedIn are the units of cov that a mutant run of package pkg runs,
// and those of them that failed.
func unmutatedIn(cov lang.CoverageMap, l lang.Language, pkg string) (units, failed []lang.Unit) {
	runs := runsIn(cov, pkg, l)
	for _, u := range cov.Units {
		if !runs(u.Package) {
			continue
		}
		units = append(units, u)
		if u.Failed {
			failed = append(failed, u)
		}
	}
	return units, failed
}
