package result

import (
	"os"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
)

// A whole-package affected unit counts as run when the coverage run reports a
// test of its package (#1071): the run reports named tests, so a whole-package
// unit ({p, ""}) matches any test of p, and the check does not fall back to
// running every test (#277). A specific unit still matches its own test. A
// package no reported test belongs to still falls back. A test of the package
// that failed under coverage is re-run plainly (settle, #118), not by running
// every test.
func TestCoverageResultWholePackageUnit(t *testing.T) {
	for _, c := range []struct {
		name  string
		units []lang.Unit
		cov   string
		rerun string
		runs  []string
	}{
		{"whole-package unit matches a passing test", []lang.Unit{{Package: "."}}, "pass test_add\n", "", []string{"deps", "map"}},
		{"specific unit matches its own test", []lang.Unit{{Package: ".", Test: "test_add"}}, "pass test_add\n", "", []string{"deps", "map"}},
		{"no reported test of the unit's package falls back", []lang.Unit{{Package: "other"}}, "pass test_add\n", "", []string{"deps", "map", "all"}},
		{"whole-package unit matches a test that failed under coverage", []lang.Unit{{Package: "."}}, "fail test_add\n", "pass test_add\n", []string{"deps", "map", "units"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			files := map[string]string{"calc.toy": toySub}
			shadow, problem := runner.ShadowWith(git.Adapter{}, root, files)
			if problem != "" {
				t.Fatal(problem)
			}
			defer func() { _ = os.RemoveAll(shadow) }()
			l := toyCanned{all: toyGreen, cov: c.cov, units: c.rerun, log: log}

			ran, timedOut, failed := coverageRun(git.Adapter{}, l, config(), root, files, c.units)
			r, _, _, problem := coverageResult(git.Adapter{}, l, config(), root, files, shadow, c.units, ran, timedOut, failed)

			if got := runs(t, log); problem != "" || r != lang.Green || !slices.Equal(got, c.runs) {
				t.Errorf("got %v %q, runs %v; want green, runs %v", r, problem, got, c.runs)
			}
		})
	}
}

// A production edit on a green tree whose affected unit is a whole package
// (#1071) is green without re-running every test, when the coverage run reports
// a passing test of that package: the whole-package unit counts as run, so no
// #277 fallback. The map of HEAD has a whole-package unit covering calc.toy;
// editing calc.toy makes it the affected unit, and the coverage run passes.
func TestAfterGreenWholePackageUnitRan(t *testing.T) {
	root, log := toyProject(t)
	l := toyCanned{dirty: toyNone, all: toyGreen, cov: "pass test_add\n", log: log}

	head, err := staleness.Scan(git.Adapter{}, root, l)
	if err != nil {
		t.Fatal(err)
	}
	head.Environment = runner.MapEnvironment(l, config(), root)
	if err := runwire.Kept.SaveHead(root, covermap.Taken{Tree: head, Map: lang.CoverageMap{
		Units:    []lang.Unit{{Package: ".", Test: "", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}}},
		Packages: map[string]string{".": "."},
	}}); err != nil {
		t.Fatal(err)
	}

	s, problem := AfterGreen(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"calc.toy": toySub})

	if got := runs(t, log); problem != "" || s.Result != lang.Green || slices.Contains(got, "all") {
		t.Errorf("got %v %q, runs %v; want green with no full fallback run", s.Result, problem, got)
	}
}
