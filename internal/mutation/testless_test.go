package mutation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// neverCrossing is toy as a lang.CrossTester that names no other package.
type neverCrossing struct{ toy.Toy }

func (neverCrossing) MutationRuns(string, string) bool { return false }

// testlessCov is the map of a tree where only e2e has a test.
func testlessCov() lang.CoverageMap {
	return lang.CoverageMap{
		Packages: map[string]string{"calc": "calc", "e2e": "e2e"},
		Units:    []lang.Unit{{Package: "e2e", Test: "test_e2e", Ran: []lang.Block{{File: "calc/calc.toy", From: 2, To: 2}}}},
	}
}

// A run of a package chooses no test if the package provably has none
// (#2130): the map of the tree has no unit of it, that tree has no test file
// of it, and the language runs only the tests of the package itself. If one
// condition does not hold, or if todd cannot read the dir, the choice is
// another.
func TestChoosesNoneForAPackageWithoutTests(t *testing.T) {
	const testFile = "test_add() {\n\t:\n}\n"
	own := testlessCov()
	own.Units = append(own.Units, lang.Unit{Package: "calc", Test: "test_add"})
	failed := testrun.MapA{Problem: "the coverage run failed (exit 1)"}
	for name, c := range map[string]struct {
		l         lang.Language     // toy, if nil
		pkg       string            // calc, if empty
		disk      map[string]string // besides calc/calc.toy
		files     map[string]string // the run's
		m         testrun.MapA
		lastGreen lang.CoverageMap
		want      bool
	}{
		"no test":                                {m: testrun.MapA{Map: testlessCov()}, want: true},
		"the run removes its test file":          {m: testrun.MapA{Map: testlessCov()}, disk: map[string]string{"calc/calc_test.toy": testFile}, files: map[string]string{"./calc/calc_test.toy": runner.Removed}, want: true},
		"the run's test file is of another":      {m: testrun.MapA{Map: testlessCov()}, files: map[string]string{"e2e/more_test.toy": testFile, "calc/sub/sub_test.toy": testFile}, want: true},
		"the run changes its production file":    {m: testrun.MapA{Map: testlessCov()}, files: map[string]string{"calc/calc.toy": "add() {\n\techo 5\n}\n"}, want: true},
		"no map":                                 {m: failed},
		"no map, the last green's stands in":     {m: failed, lastGreen: testlessCov()},
		"a unit in the map":                      {m: testrun.MapA{Map: own}},
		"a test file on disk":                    {m: testrun.MapA{Map: testlessCov()}, disk: map[string]string{"calc/calc_test.toy": testFile}},
		"the run adds the first test file":       {m: testrun.MapA{Map: testlessCov()}, files: map[string]string{"calc/calc_test.toy": testFile}},
		"the run changes the test file":          {m: testrun.MapA{Map: testlessCov()}, disk: map[string]string{"calc/calc_test.toy": testFile}, files: map[string]string{"calc/calc_test.toy": testFile + "# more\n"}},
		"the run removes one of two test files":  {m: testrun.MapA{Map: testlessCov()}, disk: map[string]string{"calc/a_test.toy": testFile, "calc/b_test.toy": testFile}, files: map[string]string{"calc/a_test.toy": runner.Removed}},
		"a dir that cannot be read":              {m: testrun.MapA{Map: testlessCov()}, pkg: "gone"},
		"a CrossTester":                          {m: testrun.MapA{Map: testlessCov()}, l: crossTesting{}},
		"a CrossTester that names no package":    {m: testrun.MapA{Map: testlessCov()}, l: neverCrossing{}},
		"a CrossTester, and a map without units": {l: crossTesting{}},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			fixture.WriteFile(t, filepath.Join(root, "calc/calc.toy"), "add() {\n\techo $(($1 + $2))\n}\n")
			for f, src := range c.disk {
				fixture.WriteFile(t, filepath.Join(root, f), src)
			}
			l, pkg := c.l, c.pkg
			if l == nil {
				l = toy.Toy{}
			}
			if pkg == "" {
				pkg = "calc"
			}
			s := BoundSelection(&testruntest.Maps{A: c.m}, l, runner.Config{TestTimeout: time.Minute}, root, c.files, SelectionFacts{LastGreen: c.lastGreen})

			if got := s.choosesNone(pkg, []string{"add"}); got != c.want {
				t.Errorf("chooses none: %v, want %v", got, c.want)
			}
		})
	}
}

// Pass one lists the mutants of a package without tests, runs none of them,
// and leaves all of them to pass two (#2130).
func TestPassOneByListsTheMutantsOfAPackageWithoutTests(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc/calc.toy":    "add() {\n\techo $(($1 + $2))\n}\n",
		"e2e/e2e_test.toy": ". ./calc/calc.toy\ntest_e2e() {\n\t[ \"$(add 1 2)\" = 3 ]\n}\n",
	})
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, Exec: runner.Exec{Metrics: filepath.Join(t.TempDir(), "metrics.jsonl")}}
	targets := map[string]cycle.Target{"calc": {Funcs: []string{"add"}}}
	s := BoundSelection(testruntest.MapOf(testlessCov()), toy.Toy{}, c, root, nil, SelectionFacts{})

	left, problem := PassOneBy(git.Adapter{}, targets, toy.Toy{}, s, c, root, nil, func(lang.Mutant) bool { return true })

	lines := preambleRunLines(t, c.Metrics)
	if problem != "" || !slices.Equal(lineNumbers(left), []int{2}) || len(lines) != 1 || lines[0]["path"] != "listing" {
		t.Errorf("survivors on lines %v, problem %q, pass 1 runs %v; want line 2, listed", lineNumbers(left), problem, lines)
	}
}
