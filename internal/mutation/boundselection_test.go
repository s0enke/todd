package mutation

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

const (
	boundAdd   = "add() {\n\techo $(($1 + $2))\n}\n"
	boundTests = "test_add() {\n\tadd 2 3\n}\ntest_two() {\n\t:\n}\n"
	// boundEdit changes test_two of boundTests and adds test_new.
	boundEdit = "test_add() {\n\tadd 2 3\n}\ntest_two() {\n\tadd 1 1\n}\ntest_new() {\n\tadd 4 4\n}\n"
)

// boundUnit is a unit of the root package that ran lines from to to of
// calc.toy.
func boundUnit(test string, from, to int) lang.Unit {
	return lang.Unit{Package: ".", Test: test, Elapsed: time.Second, CPU: time.Second, Ran: []lang.Block{{File: "calc.toy", From: from, To: to}}}
}

func boundMap(units ...lang.Unit) lang.CoverageMap {
	return lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units}
}

// A bound selection chooses by the port's map of the root with the run's
// files set, and names the edit's tests only if those files hold the edit
// (#2126): else the run's tree does not have them. The map lacks test_two,
// which the tree has: with the edit it is named all the same (#1903).
func TestBoundSelectionCountsTheEditOnlyInItsOwnTree(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": boundAdd, "calc_test.toy": boundTests})
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"the run's files hold the edit", map[string]string{"calc_test.toy": boundEdit}, []string{"test_add", "test_new", "test_two"}},
		{"the run is on the tree before the edit", map[string]string{"calc.toy": boundAdd}, []string{"test_add"}},
		{"the run's files hold another content", map[string]string{"calc_test.toy": boundTests}, []string{"test_add"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			port := &testruntest.Maps{A: testrun.MapA{Map: boundMap(boundUnit("test_add", 1, 3))}}

			s := BoundSelection(port, toy.Toy{}, runner.Config{}, root, tc.files, SelectionFacts{File: "calc_test.toy", Content: boundEdit})

			if got := s.For(".", []string{"add"}); !slices.Equal(got.Tests, tc.want) {
				t.Errorf("choice %+v, want the tests %q", got, tc.want)
			}
			if want := []testrun.MapQ{{Root: root, Files: tc.files}}; !reflect.DeepEqual(port.Asked, want) {
				t.Errorf("asked %+v, want %+v", port.Asked, want)
			}
		})
	}
}

// An edit that empties a test file names the tests it removes, but not in a
// run on the tree before it.
func TestBoundSelectionLeavesOutTestsAnEditRemovesLater(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": boundAdd, "calc_test.toy": boundTests})
	port := &testruntest.Maps{A: testrun.MapA{Map: boundMap(boundUnit("test_add", 1, 3))}}

	got := BoundSelection(port, toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{File: "calc_test.toy"}).For(".", []string{"add"})

	if !slices.Equal(got.Tests, []string{"test_add"}) {
		t.Errorf("choice %+v, want only test_add", got)
	}
}

// If the port gives no map, the whole package runs, with the port's reason
// (#1326).
func TestBoundSelectionWithoutAMapRunsTheWholePackage(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": boundAdd})
	port := &testruntest.Maps{A: testrun.MapA{Problem: "the coverage run failed (exit 1)"}}

	got := BoundSelection(port, toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{}).For(".", []string{"add"})

	if got.Tests != nil || got.Whole != "no map: the coverage run failed (exit 1)" {
		t.Errorf("choice %+v, want the whole package for the port's reason", got)
	}
}

// The map's lines are those of the run's files, also of a file that is not
// the edited one: test_sub ran lines 4-6, which are sub on disk and add in
// the run's tree.
func TestBoundSelectionReadsTheRunsFiles(t *testing.T) {
	sub := "sub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": boundAdd + sub})
	port := &testruntest.Maps{A: testrun.MapA{Map: boundMap(boundUnit("test_add", 4, 6), boundUnit("test_sub", 1, 3))}}

	got := BoundSelection(port, toy.Toy{}, runner.Config{}, root, map[string]string{"calc.toy": sub + boundAdd}, SelectionFacts{}).For(".", []string{"add"})

	if !slices.Equal(got.Tests, []string{"test_add"}) {
		t.Errorf("choice %+v, want only test_add", got)
	}
}

// The question is about the check's tree: what a diff run adds to its files
// is left out (#1789).
func TestBoundSelectionAsksWithoutADiffRunsFiles(t *testing.T) {
	port := &testruntest.Maps{}

	BoundSelection(port, toy.Toy{}, runner.Config{}, "root", map[string]string{"calc.toy": boundAdd, ".todd-new": "", ".todd-base/calc.toy": ""}, SelectionFacts{})

	if want := []testrun.MapQ{{Root: "root", Files: map[string]string{"calc.toy": boundAdd}}}; !reflect.DeepEqual(port.Asked, want) {
		t.Errorf("asked %+v, want %+v", port.Asked, want)
	}
}

// The reach is listed on the tree with the edit, so an edited test in it
// keeps the whole tree's key, also where the run's tree is the one before
// the edit (#1391): the detection map's key does not change.
func TestBoundSelectionKeepsTheTreesKeyForAnEditedTestOfTheReach(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc/calc.toy": boundAdd, "calc/calc_test.toy": boundTests})
	unit := lang.Unit{Package: "calc", Test: "test_add", Read: &lang.Reads{}}
	port := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: map[string]string{"calc": "calc"}, Units: []lang.Unit{unit}}}}
	reach := map[string]map[string]bool{"calc": {"calc": true}}
	for content, known := range map[string]bool{boundTests: true, boundEdit: false} {
		s := BoundSelection(port, toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{File: "calc/calc_test.toy", Content: content, Reach: reach})
		if got := s.reachDirs("calc"); (got != nil) != known {
			t.Errorf("reach %v with the test file %q, want it known: %v", got, content, known)
		}
	}
}

// An existing test that the map lacks settles by the port's second question,
// and the package runs through the helper (#1903).
func TestBoundSelectionsTestThatTheMapLacksRunsOnceMore(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": boundAdd, "calc_test.toy": boundTests})
	files := map[string]string{"calc_test.toy": "test_add() {\n\tadd 2 3\n}\ntest_two() {\n\tadd 1 1\n}\n"}
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	var runs []lang.PassOneRun
	var reruns []lang.MutationRun
	l := answeredPassOne{recordingPassOne{deferringPassOne{preparingPassOne{base, nil}, &runs}, &reruns}}
	var heard domaineventtest.Memory
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Exec: runner.Exec{Events: &heard}}
	add, two := boundUnit("test_add", 1, 3), boundUnit("test_two", 1, 3)
	port := answeringAgain{testrun.MapA{Map: boundMap(add)}, testrun.MapA{Map: boundMap(add, two), Ran: []lang.Unit{two}}}
	s := BoundSelection(port, l, c, root, files, SelectionFacts{File: "calc_test.toy", Content: files["calc_test.toy"]})

	_, problem := setByAsking(nil, port, git.Adapter{}, l, s, c, parseStatus("e"), root, ".", files, []string{"add"})

	if problem != "" {
		t.Fatal(problem)
	}
	if len(runs) == 0 || !slices.Equal(runs[0].Tests, []string{"test_add", "test_two"}) {
		t.Errorf("helper runs %+v, want one of test_add and test_two", runs)
	}
	if planned := plannedRuns(t, &heard); len(planned) != 1 || planned[0].Path != "helper" || planned[0].PreambleWhy != "" {
		t.Errorf("planned runs %+v, want one of the helper, with no reason", planned)
	}
}
