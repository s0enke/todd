package base

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

const (
	movedCalc    = add + sub
	movedAdd     = "test_add() {\n\tadd 2 3\n}\n"
	movedSub     = "test_sub() {\n\tsub 3 2\n}\n"
	movedOlder   = "test_sub() {\n\tsub 9 9\n}\n"
	movedNew     = "test_new() {\n\tadd 1 1\n}\n"
	movedDeleted = add + "sub() {\n}\n" // movedCalc without sub's line
	movedLacks   = "todd has no map of the last green's "
)

// movedUnits ran calc/calc.toy (add's and sub's line) and, in a package of
// its own, other/other.toy.
func movedUnits() []lang.Unit {
	return []lang.Unit{
		{Package: "calc", Test: "test_add", Ran: []lang.Block{{File: "calc/calc.toy", From: 2, To: 2}}},
		{Package: "calc", Test: "test_sub", Ran: []lang.Block{{File: "calc/calc.toy", From: 5, To: 5}}},
		{Package: "other", Test: "test_mul", Ran: []lang.Block{{File: "other/other.toy", From: 2, To: 2}}},
	}
}

// movedMap is greenMapOf movedUnits with their packages, where green is on
// disk but for the files of now.
func movedMap(t *testing.T, green, mapped, now map[string]string) GreenMap {
	t.Helper()
	g := greenMapOf(t, green, mapped, movedUnits())
	g.Map.Packages = map[string]string{"calc": "calc", "other": "other"}
	for _, files := range []map[string]string{green, now} {
		for f, src := range files {
			fixture.WriteFile(t, filepath.Join(g.root, filepath.FromSlash(f)), src)
		}
	}
	return g
}

// with is files with file set to content.
func with(files map[string]string, file, content string) map[string]string {
	out := map[string]string{file: content}
	for f, src := range files {
		if f != file {
			out[f] = src
		}
	}
	return out
}

// The map moves through the production deletions since the last green
// (#1026): a deleted line leaves, a kept one stays, and other files' lines
// too.
func TestGreenMapMoved(t *testing.T) {
	green := map[string]string{"calc/calc.toy": movedCalc, "calc/calc_test.toy": movedAdd + movedSub, "other/other.toy": mul}
	g := movedMap(t, green, green, map[string]string{"calc/calc.toy": movedDeleted})

	cov, problem := g.Moved(noRepoAt(t, g.root))

	want := movedUnits()
	want[1].Ran = nil
	if problem != "" || !reflect.DeepEqual(cov.Units, want) {
		t.Errorf("got %+v, %q; want %+v", cov.Units, problem, want)
	}
}

// What the map does not tell of the last green is a problem, and only
// that: a test's version counts if the test ran a production file changed
// since (#1315, #1382), and a test file new since the map if its package
// is one of the change's (#1318).
func TestGreenMapMovedProblem(t *testing.T) {
	green := map[string]string{"calc/calc.toy": movedCalc, "calc/calc_test.toy": movedAdd + movedSub, "other/other.toy": mul, "other/other_test.toy": "test_mul() {\n\tmul 2 3\n}\n"}
	deleted := map[string]string{"calc/calc.toy": movedDeleted}
	for _, tc := range []struct {
		name               string
		green, mapped, now map[string]string
		want               string
	}{
		{"a production file it ran at another version", green, with(green, "other/other.toy", add), nil, "the last green's map is of another version of other/other.toy"},
		{"a changed production file it did not run, at another version", with(green, "calc/no.toy", mul+sub), with(green, "calc/no.toy", add), map[string]string{"calc/no.toy": mul}, "the last green's map is of another version of calc/no.toy"},
		{"a production file new since the last green", green, green, map[string]string{"calc/no.toy": mul}, "the last green's map is of another version of calc/no.toy"},
		{"a change that adds", green, green, map[string]string{"calc/calc.toy": movedCalc + mul}, "calc/calc.toy has changed by more than deletions since the last green"},
		{"a test of the removal changed since the map", green, with(green, "calc/calc_test.toy", movedAdd+movedOlder), deleted, movedLacks + "test_sub to judge it against (#1315)"},
		{"a test changed since the map, no production change", green, with(green, "calc/calc_test.toy", movedAdd+movedOlder), nil, ""},
		{"a test of another package changed since the map", green, with(green, "other/other_test.toy", "test_mul() {\n\tmul 9 9\n}\n"), deleted, ""},
		{"a test new in its file since the map", with(green, "calc/calc_test.toy", movedAdd+movedSub+movedNew), green, deleted, ""}, // the known gap (#1846)
		{"a test file new since the map", with(green, "calc/new_test.toy", movedNew), green, deleted, movedLacks + "test_new to judge it against (#1315)"},
		{"a test file new since the map, no production change", with(green, "calc/new_test.toy", movedNew), green, nil, ""},
		{"a test file new since the map in another package", with(green, "other/new_test.toy", movedNew), green, deleted, ""},
		{"a test file new since the map in a package it cannot tell", with(green, "far/new_test.toy", movedNew), green, deleted, movedLacks + "test_new to judge it against (#1315)"},
		{"in a package it cannot tell, no production change", with(green, "far/new_test.toy", movedNew), green, nil, ""},
		{"in another package and in one it cannot tell", with(with(green, "other/new_test.toy", movedNew), "zoo/new_test.toy", movedNew), green, deleted, movedLacks + "test_new to judge it against (#1315)"},
		{"a production file new since the map, with a function named as a test", with(green, "calc/lib.toy", movedNew), green, deleted, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := movedMap(t, tc.green, tc.mapped, tc.now)

			cov, problem := g.Moved(noRepoAt(t, g.root))

			if problem != tc.want || problem != "" && cov.Units != nil {
				t.Errorf("got %+v, %q; want %q", cov.Units, problem, tc.want)
			}
		})
	}
}

// A test file new since the map counts in the package of a changed
// production file that no unit ran, and where a unit of another package
// ran the change (#1318).
func TestGreenMapMovedNewTestFilesPackages(t *testing.T) {
	const want = movedLacks + "test_new to judge it against (#1315)"
	t.Run("the changed file's", func(t *testing.T) {
		green := map[string]string{"calc/calc.toy": movedCalc, "other/other.toy": mul, "idle/idle.toy": add, "idle/idle_test.toy": movedNew}
		mapped := map[string]string{"calc/calc.toy": movedCalc, "other/other.toy": mul, "idle/idle.toy": add}
		g := movedMap(t, green, mapped, map[string]string{"idle/idle.toy": "add() {\n}\n"})
		g.Map.Packages["idle"] = "idle"

		if _, problem := g.Moved(noRepoAt(t, g.root)); problem != want {
			t.Errorf("problem = %q, want %q", problem, want)
		}
	})
	t.Run("a test's that ran it", func(t *testing.T) {
		mapped := map[string]string{"calc/calc.toy": movedCalc, "other/other.toy": mul}
		g := movedMap(t, with(mapped, "other/new_test.toy", movedNew), mapped, map[string]string{"calc/calc.toy": movedDeleted})
		g.Map.Units[2].Ran = append(g.Map.Units[2].Ran, lang.Block{File: "calc/calc.toy", From: 2, To: 2})

		if _, problem := g.Moved(noRepoAt(t, g.root)); problem != want {
			t.Errorf("problem = %q, want %q", problem, want)
		}
	})
}

// A removal's end keeps the map's own test files and adds the shapes of
// the tests it ran again (RemovalEndedRun): a new test file the map has the
// shapes of lacks nothing.
func TestGreenMapMovedNewTestFileWithTheMapsShapes(t *testing.T) {
	mapped := map[string]string{"calc/calc.toy": movedCalc, "other/other.toy": mul}
	g := movedMap(t, with(mapped, "calc/new_test.toy", movedNew), mapped, map[string]string{"calc/calc.toy": movedDeleted})
	tests, err := toy.Toy{}.Tests([]byte(movedNew))
	if err != nil {
		t.Fatal(err)
	}
	g.Tree.Tests["calc/new_test.toy"] = covermap.TestFile{Tests: tests}

	if _, problem := g.Moved(noRepoAt(t, g.root)); problem != "" {
		t.Errorf("problem = %q, want none", problem)
	}
}

// A test file of the map's own version has the map's tests, whatever
// shapes the map holds of it.
func TestGreenMapMovedSkipsATestFileOfItsVersion(t *testing.T) {
	green := map[string]string{"calc/calc.toy": movedCalc, "calc/calc_test.toy": movedAdd + movedSub, "other/other.toy": mul}
	g := movedMap(t, green, green, map[string]string{"calc/calc.toy": movedDeleted})
	delete(g.Tree.Tests, "calc/calc_test.toy")

	if _, problem := g.Moved(noRepoAt(t, g.root)); problem != "" {
		t.Errorf("problem = %q, want none", problem)
	}
}

// keepless is an adapter that can't tell the lines a deletion keeps.
type keepless struct{ lang.Language }

// Without a map, or an adapter that tells the kept lines, there is nothing
// to move.
func TestGreenMapMovedWithoutMapOrKeeper(t *testing.T) {
	const want = "todd has no map of the last green that it can move through this removal"
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := t.TempDir()
	if _, problem := MapAgainst(runwire.Kept, toy.Toy{}, runner.Config{}, root, Record{}).Moved(noRepoAt(t, root)); problem != want {
		t.Errorf("no map: problem = %q, want %q", problem, want)
	}
	g := greenMapOf(t, nil, nil, nil)
	if _, problem := MapAgainst(runwire.Kept, keepless{toy.Toy{}}, runner.Config{}, g.root, Record{}).Moved(noRepoAt(t, g.root)); problem != want {
		t.Errorf("no keeper: problem = %q, want %q", problem, want)
	}
}
