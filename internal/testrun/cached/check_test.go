package cached

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// checkOf is the cache of a check of a new project, with its store in a
// temporary directory, and the lines it logs.
func checkOf(t *testing.T) (Check, *[]string) {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "calc.toy"), []byte("add\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	store := outcomes.StartWith(vcstest.Memory{T: t, Top: root, NoRepo: true}, t.TempDir(), outcomes.Run{Root: root, Clone: root}, []byte("toolchain"), true)
	if store == nil {
		t.Fatal("no store")
	}
	var lines []string
	log := func(msg string, args ...any) { lines = append(lines, fmt.Sprint(msg, " ", args)) }
	return Check{
		Store:  func() *outcomes.Check { return store },
		Root:   root,
		Log:    log,
		Events: lined(log),
	}, &lines
}

// argv is a command of the store, spelled out: the tests pin the keys that
// the stores in use hold.
func argv(words ...string) outcomes.Command {
	return func(func([]lang.Unit) time.Duration) []string { return words }
}

func outcome(id lang.UnitID, passed bool) outcomes.Outcome {
	r := lang.Red
	if passed {
		r = lang.Green
	}
	return outcomes.Outcome{Result: r, Units: map[lang.UnitID]bool{id: passed}}
}

func unitsOf(pkg string, tests ...string) []lang.Unit {
	units := []lang.Unit{}
	for _, test := range tests {
		units = append(units, lang.Unit{Package: pkg, Test: test})
	}
	return units
}

// The cache of a check gives each named unit's stored result for the tree
// asked for (Q88) and leaves the others to a run. A confirmation run (Q89),
// a run that the caller times (Q136) and another root's tree (#1295) take
// none, nor does a whole package or a run of every unit. An entry of the kind
// "tests" is from before #1077 and proves nothing. A question that looked in
// the store logs one line: a hit or a miss (#698).
func TestCheckTakesStoredResults(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		change func(*Check, *testrun.UnitsQ)
		units  []lang.Unit
		known  map[lang.UnitID]bool
		rest   []lang.Unit
		lines  []string
	}{
		{"a part stored", nil, unitsOf("p", "a", "b", "a/x", "c"),
			map[lang.UnitID]bool{{"p", "a"}: true, {"p", "b"}: false, {"p", "a/x"}: true}, unitsOf("p", "c"),
			[]string{"store hit [store tests hits 3 runs 1 own_clone 3]"}},
		{"each stored", nil, unitsOf("p", "a", "b"),
			map[lang.UnitID]bool{{"p", "a"}: true, {"p", "b"}: false}, unitsOf("p"),
			[]string{"store hit [store tests hits 2 runs 0 own_clone 2]"}},
		{"one stored", nil, unitsOf("p", "a"),
			map[lang.UnitID]bool{{"p", "a"}: true}, unitsOf("p"),
			[]string{"store hit [store tests hits 1 runs 0 own_clone 1]"}},
		{"none stored", nil, unitsOf("p", "c", "d"),
			map[lang.UnitID]bool{}, unitsOf("p", "c", "d"),
			[]string{"store miss [store tests runs 2]"}},
		{"an old entry", nil, unitsOf("p", "old"),
			map[lang.UnitID]bool{}, unitsOf("p", "old"),
			[]string{"store miss [store tests runs 1]"}},
		{"another package's", nil, unitsOf("q", "a"),
			map[lang.UnitID]bool{}, unitsOf("q", "a"),
			[]string{"store miss [store tests runs 1]"}},
		{"another files set", func(_ *Check, q *testrun.UnitsQ) { q.Files = map[string]string{"calc.toy": "sub\n"} }, unitsOf("p", "a"),
			map[lang.UnitID]bool{}, unitsOf("p", "a"),
			[]string{"store miss [store tests runs 1]"}},
		{"a confirmation run", func(c *Check, _ *testrun.UnitsQ) { c.Confirm = true }, unitsOf("p", "a"),
			map[lang.UnitID]bool{}, unitsOf("p", "a"), nil},
		{"a timed run", func(_ *Check, q *testrun.UnitsQ) { q.Timed = true }, unitsOf("p", "a"),
			map[lang.UnitID]bool{}, unitsOf("p", "a"), nil},
		{"another root", func(_ *Check, q *testrun.UnitsQ) { q.Root = "/elsewhere" }, unitsOf("p", "a"),
			map[lang.UnitID]bool{}, unitsOf("p", "a"), nil},
		{"no store", func(c *Check, _ *testrun.UnitsQ) { c.Store = nil }, unitsOf("p", "a"),
			map[lang.UnitID]bool{}, unitsOf("p", "a"), nil},
		{"a store that did not start", func(c *Check, _ *testrun.UnitsQ) { c.Store = func() *outcomes.Check { return nil } }, unitsOf("p", "a"),
			map[lang.UnitID]bool{}, unitsOf("p", "a"), nil},
		{"a whole package", nil, unitsOf("p", ""),
			map[lang.UnitID]bool{}, unitsOf("p", ""), nil},
		{"no unit", nil, unitsOf("p"), map[lang.UnitID]bool{}, unitsOf("p"), nil},
		{"every unit", nil, nil, map[lang.UnitID]bool{}, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, lines := checkOf(t)
			for id, passed := range map[lang.UnitID]bool{{"p", "a"}: true, {"p", "b"}: false, {"p", "a/x"}: true, {"p", ""}: true} {
				c.Store().Put(nil, argv("whole-tests", id[0], id[1]), outcome(id, passed))
			}
			c.Store().Put(nil, argv("tests", "p", "old"), outcome(lang.UnitID{"p", "old"}, true))
			q := testrun.UnitsQ{Root: c.Root, Units: tc.units}
			if tc.change != nil {
				tc.change(&c, &q)
			}

			known, rest := c.Take(q)

			if !maps.Equal(known, tc.known) || !reflect.DeepEqual(rest, tc.rest) {
				t.Errorf("took %v and left %#v, want %v and %#v", known, rest, tc.known, tc.rest)
			}
			if !reflect.DeepEqual(*lines, tc.lines) {
				t.Errorf("logged %q, want %q", *lines, tc.lines)
			}
		})
	}
}

// The cache of a check stores each result of a run under its unit's key, also
// of a confirmation run. It stores none of an amber run, whose failures are
// no test's own, of a run that the caller times (Q136) and of another root's
// tree (#1295). A run asked for a data set of a test proves nothing of the
// test itself, also if it was asked for the test or its package too (#1077).
func TestCheckPutsResults(t *testing.T) {
	t.Parallel()
	a, ax, b := lang.UnitID{"p", "a"}, lang.UnitID{"p", "a/x"}, lang.UnitID{"p", "b"}
	ran := map[lang.UnitID]bool{a: true, ax: true, b: false}
	each, none := []lang.UnitID{a, ax, b}, []lang.UnitID(nil)
	notA := []lang.UnitID{ax, b}
	for _, tc := range []struct {
		name   string
		change func(*Check, *testrun.UnitsQ)
		units  []lang.Unit
		cause  string
		stored []lang.UnitID
	}{
		{"every unit", nil, nil, "", each},
		{"the test", nil, unitsOf("p", "a"), "", each},
		{"the package", nil, unitsOf("p", ""), "", each},
		{"a data set", nil, unitsOf("p", "a/x"), "", notA},
		{"a data set and the test", nil, unitsOf("p", "a/x", "a"), "", notA},
		{"the package and a data set", nil, unitsOf("p", "", "a/x"), "", notA},
		{"another package's data set", nil, unitsOf("q", "a/x"), "", each},
		{"a confirmation run", func(c *Check, _ *testrun.UnitsQ) { c.Confirm = true }, nil, "", each},
		{"an amber run", nil, nil, "compile-error", none},
		{"a timed run", func(_ *Check, q *testrun.UnitsQ) { q.Timed = true }, nil, "", none},
		{"another root", func(_ *Check, q *testrun.UnitsQ) { q.Root = "/elsewhere" }, nil, "", none},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, _ := checkOf(t)
			files := map[string]string{"calc.toy": "sub\n"}
			q := testrun.UnitsQ{Root: c.Root, Files: files, Units: tc.units}
			if tc.change != nil {
				tc.change(&c, &q)
			}

			c.Put(q, testrun.UnitsA{Cause: tc.cause, Results: ran})

			want := map[lang.UnitID]outcomes.Outcome{}
			for _, id := range tc.stored {
				want[id] = outcome(id, ran[id])
			}
			got := map[lang.UnitID]outcomes.Outcome{}
			for id := range ran {
				if o, ok := c.Store().Get(files, argv("whole-tests", id[0], id[1])); ok {
					got[id] = o
				}
				if _, ok := c.Store().Get(nil, argv("whole-tests", id[0], id[1])); ok {
					t.Errorf("%v is stored for the tree without the files set", id)
				}
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("stored %v, want %v", got, want)
			}
		})
	}
}
