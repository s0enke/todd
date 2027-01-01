package cached

import (
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// Results takes each name's stored units for the tree (Q88, #595) and asks
// its inner adapter for the other names only, for nothing if each has them.
// With the units of the names it first takes a name whose units each have a
// stored result (#1077), if a run by name saw the tree build; a confirmation
// run (Q89) takes none of those. The names of another root are taken as any
// others (#1592). A rest that gives zero tests
// is gone if a name is stored by a run of it; beside names taken by their
// units alone it may be a package that failed before its tests, so those
// names run with it once more. One line tells the names taken and run (#698).
func TestResultsRunsOnlyTheNamesNotStored(t *testing.T) {
	t.Parallel()
	type results = map[lang.UnitID]bool
	type unitsOf = map[string][]lang.UnitID
	pa, qa, ax := lang.UnitID{"p", "a"}, lang.UnitID{"q", "a"}, lang.UnitID{"p", "a/x"}
	pb, pc := lang.UnitID{"p", "b"}, lang.UnitID{"p", "c"}
	green := func(units results) testrun.NamedA { return testrun.NamedA{Result: lang.Green, Units: units} }
	red := func(units results) testrun.NamedA { return testrun.NamedA{Result: lang.Red, Units: units} }
	zero := testrun.NamedA{Result: lang.Amber, Cause: "zero-tests"}
	hit := func(line string) []string { // the clone stored each hit itself
		return []string{"store hit [store named tests " + line + " own_clone " + strings.Fields(line)[1] + "]"}
	}
	miss := func(line string) []string { return []string{"store miss [store named tests " + line + "]"} }
	of := unitsOf{"a": {pa, qa}, "b": {pb}, "c": {pc}}
	for _, tc := range []struct {
		name   string
		byName map[string]results // stored by runs of the names
		units  results            // stored by any run; the tree is known to build
		unseen bool               // no run by name saw it build
		change func(*Check, *testrun.NamedQ)
		of     unitsOf // nil: the question has none
		names  []string
		runs   []testrun.NamedA
		asked  [][]string
		want   testrun.NamedA
		lines  []string
		scans  int
	}{
		{name: "none stored", names: []string{"a", "b"},
			runs: []testrun.NamedA{red(results{pa: true, ax: true, pb: false})}, asked: [][]string{{"a", "b"}},
			want: red(results{pa: true, ax: true, pb: false}), lines: miss("runs 2")},
		{name: "none stored, zero tests", names: []string{"a"},
			runs: []testrun.NamedA{zero}, asked: [][]string{{"a"}}, want: zero, lines: miss("runs 1")},
		{name: "units stored, and no units in the question", units: results{pa: true, qa: true}, names: []string{"a"},
			runs: []testrun.NamedA{zero}, asked: [][]string{{"a"}}, want: zero, lines: miss("runs 1")},
		{name: "each stored", byName: map[string]results{"a": {pa: true, qa: true}, "b": {pb: false}}, names: []string{"a", "b"},
			want: red(results{pa: true, qa: true, pb: false}), lines: hit("hits 2 runs 0")},
		{name: "one stored", byName: map[string]results{"a": {pa: true}}, names: []string{"a"},
			want: green(results{pa: true}), lines: hit("hits 1 runs 0")},
		{name: "a part stored", byName: map[string]results{"a": {pa: true}}, names: []string{"a", "c"},
			runs: []testrun.NamedA{green(results{pc: true})}, asked: [][]string{{"c"}},
			want: green(results{pa: true, pc: true}), lines: hit("hits 1 runs 1")},
		{name: "a part stored, red, and a green run", byName: map[string]results{"a": {pa: false}}, names: []string{"a", "c"},
			runs: []testrun.NamedA{green(results{pc: true})}, asked: [][]string{{"c"}},
			want: red(results{pa: false, pc: true}), lines: hit("hits 1 runs 1")},
		{name: "a part stored, and a red run", byName: map[string]results{"a": {pa: true}}, names: []string{"a", "c"},
			runs: []testrun.NamedA{red(results{pc: false})}, asked: [][]string{{"c"}},
			want: red(results{pa: true, pc: false}), lines: hit("hits 1 runs 1")},
		{name: "a part stored, and an amber run", byName: map[string]results{"a": {pa: true}}, names: []string{"a", "c"},
			runs: []testrun.NamedA{{Result: lang.Amber, Cause: "panic", Units: results{pc: false}}}, asked: [][]string{{"c"}},
			want: testrun.NamedA{Result: lang.Amber, Cause: "panic", Units: results{pa: true, pc: false}}, lines: hit("hits 1 runs 1")},
		{name: "a part stored, and the rest gone", byName: map[string]results{"a": {pa: true}}, names: []string{"a", "c"},
			runs: []testrun.NamedA{zero}, asked: [][]string{{"c"}},
			want: green(results{pa: true}), lines: hit("hits 1 runs 1")},
		{name: "another root", byName: map[string]results{"a": {pa: true}}, names: []string{"a"},
			change: func(_ *Check, q *testrun.NamedQ) { q.Root = "/elsewhere" },
			want:   green(results{pa: true}), lines: hit("hits 1 runs 0")},
		{name: "another files set", byName: map[string]results{"a": {pa: true}}, names: []string{"a"},
			change: func(_ *Check, q *testrun.NamedQ) { q.Files = nil },
			runs:   []testrun.NamedA{zero}, asked: [][]string{{"a"}}, want: zero, lines: miss("runs 1")},
		{name: "no store", names: []string{"a"}, of: of,
			change: func(c *Check, _ *testrun.NamedQ) { c.Store = nil },
			runs:   []testrun.NamedA{zero}, asked: [][]string{{"a"}}, want: zero},
		{name: "no name", runs: []testrun.NamedA{zero}, asked: [][]string{nil}, want: zero},

		{name: "each unit stored", units: results{pa: true, qa: true}, of: of, names: []string{"a"},
			want: green(results{pa: true, qa: true}), lines: hit("hits 1 runs 0"), scans: 1},
		{name: "each unit stored, one red", units: results{pa: true, qa: false}, of: of, names: []string{"a"},
			want: red(results{pa: true, qa: false}), lines: hit("hits 1 runs 0"), scans: 1},
		{name: "each unit stored, of another root", units: results{pa: true, qa: true}, of: of, names: []string{"a"},
			change: func(_ *Check, q *testrun.NamedQ) { q.Root = "/elsewhere" },
			want:   green(results{pa: true, qa: true}), lines: hit("hits 1 runs 0"), scans: 1},
		{name: "each unit stored, no build seen", units: results{pa: true, qa: true}, unseen: true, of: of, names: []string{"a"},
			runs: []testrun.NamedA{zero}, asked: [][]string{{"a"}}, want: zero, lines: miss("runs 1")},
		{name: "each unit stored, a confirmation run", units: results{pa: true, qa: true}, of: of, names: []string{"a"},
			change: func(c *Check, _ *testrun.NamedQ) { c.Confirm = true },
			runs:   []testrun.NamedA{zero}, asked: [][]string{{"a"}}, want: zero, lines: miss("runs 1")},
		{name: "a unit of another package not stored", units: results{pa: true}, of: of, names: []string{"a"},
			runs: []testrun.NamedA{green(results{pa: true, qa: true})}, asked: [][]string{{"a"}},
			want: green(results{pa: true, qa: true}), lines: miss("runs 1"), scans: 1},
		{name: "a name of no unit", units: results{pa: true, qa: true}, of: of, names: []string{"d", "a"},
			runs: []testrun.NamedA{green(results{{"p", "d"}: true})}, asked: [][]string{{"d"}},
			want: green(results{pa: true, qa: true, {"p", "d"}: true}), lines: hit("hits 1 runs 1"), scans: 1},
		{name: "one by its units, red, one by name and a green run", byName: map[string]results{"b": {pb: true}}, units: results{pa: false, qa: true},
			of: unitsOf{"a": {pa, qa}}, names: []string{"a", "b", "c"},
			runs: []testrun.NamedA{green(results{pc: true})}, asked: [][]string{{"c"}},
			want: red(results{pa: false, qa: true, pb: true, pc: true}), lines: hit("hits 2 runs 1"), scans: 1},
		{name: "one by its units and one by name", byName: map[string]results{"b": {pb: false}}, units: results{pa: true, qa: true},
			of: unitsOf{"a": {pa, qa}}, names: []string{"a", "b"},
			want: red(results{pa: true, qa: true, pb: false}), lines: hit("hits 2 runs 0"), scans: 1},

		{name: "one by its units and an empty rest", units: results{pa: true, qa: true}, of: of, names: []string{"none", "a"},
			runs: []testrun.NamedA{zero, green(results{pa: true})}, asked: [][]string{{"none"}, {"a", "none"}},
			want: green(results{pa: true}), lines: hit("hits 1 runs 1"), scans: 1},
		{name: "one by its units and by name, and an empty rest", byName: map[string]results{"a": {pa: true}}, units: results{pa: false, qa: true},
			of: of, names: []string{"a", "none"}, runs: []testrun.NamedA{zero}, asked: [][]string{{"none"}},
			want: green(results{pa: true}), lines: hit("hits 1 runs 1"), scans: 1},
		{name: "two by their units, one by name too, and an empty rest", byName: map[string]results{"b": {pb: false}}, units: results{pb: false, pc: true},
			of: of, names: []string{"b", "c", "none"},
			runs: []testrun.NamedA{zero, green(results{pc: true})}, asked: [][]string{{"none"}, {"c", "none"}},
			want: red(results{pb: false, pc: true}), lines: hit("hits 2 runs 1"), scans: 1},
		{name: "one by its units, one by name, and an empty rest", byName: map[string]results{"b": {pb: true}}, units: results{pc: false},
			of: unitsOf{"c": {pc}}, names: []string{"b", "c", "none"},
			runs: []testrun.NamedA{zero}, asked: [][]string{{"none"}},
			want: red(results{pb: true, pc: false}), lines: hit("hits 2 runs 1"), scans: 1},
		{name: "one by its units and a rest that timed out", units: results{pc: true}, of: of, names: []string{"c", "slow"},
			runs: []testrun.NamedA{{Result: lang.Amber, Cause: "zero-tests", TimedOut: true}}, asked: [][]string{{"slow"}},
			want: testrun.NamedA{Result: lang.Green, Units: results{pc: true}, TimedOut: true}, lines: hit("hits 1 runs 1"), scans: 1},
		{name: "one by its units and a rest that did not start", units: results{pc: true}, of: of, names: []string{"c", "d"},
			runs: []testrun.NamedA{{Result: lang.Amber, Cause: "zero-tests", Problem: "no Docker"}}, asked: [][]string{{"d"}},
			want: testrun.NamedA{Result: lang.Green, Units: results{pc: true}, Problem: "no Docker"}, lines: hit("hits 1 runs 1"), scans: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			check, lines := checkOf(t)
			q := testrun.NamedQ{Root: check.Root, Files: map[string]string{"calc.toy": "sub\n"}, Names: tc.names, Dir: "/copy"}
			for name, units := range tc.byName {
				check.Store().Put(q.Files, argv("named", name), outcomes.Outcome{Result: lang.Green, Units: units})
			}
			for id, passed := range tc.units {
				check.Store().Put(q.Files, argv("whole-tests", id[0], id[1]), outcome(id, passed))
			}
			if !tc.unseen {
				check.Store().Put(q.Files, argv("builds"), outcomes.Outcome{Result: lang.Green})
			}
			scans := 0
			if tc.of != nil {
				q.UnitsOf = func() map[string][]lang.UnitID { scans++; return tc.of }
			}
			if tc.change != nil {
				tc.change(&check, &q)
			}
			var asked []testrun.NamedQ
			for _, names := range tc.asked {
				asked = append(asked, testrun.NamedQ{Root: q.Root, Files: q.Files, Names: names, Dir: "/copy"})
			}
			inner := &testruntest.Results{NamedA: append(tc.runs, testrun.NamedA{Problem: "not to be asked"})}

			got := Results{Inner: inner, Check: check}.Named(q)

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("answer %+v, want %+v", got, tc.want)
			}
			if !reflect.DeepEqual(inner.AskedNames, asked) {
				t.Errorf("asked %+v, want %+v", inner.AskedNames, asked)
			}
			if !reflect.DeepEqual(*lines, tc.lines) || scans != tc.scans {
				t.Errorf("logged %q and scanned %d times, want %q and %d", *lines, scans, tc.lines, tc.scans)
			}
		})
	}
}

// A confirmation run takes no name's stored run (Q89, #1592): each name runs,
// and the fresh result is the answer and replaces the stored one.
func TestResultsConfirmsEachName(t *testing.T) {
	t.Parallel()
	id := lang.UnitID{"p", "a"}
	check, lines := checkOf(t)
	check.Confirm = true
	key := argv("named", "a")
	check.Store().Put(nil, key, outcome(id, false))
	fresh := testrun.NamedA{Result: lang.Green, Units: map[lang.UnitID]bool{id: true}}
	inner := &testruntest.Results{NamedA: []testrun.NamedA{fresh}}

	got := Results{Inner: inner, Check: check}.Named(testrun.NamedQ{Root: check.Root, Names: []string{"a"}})

	if !reflect.DeepEqual(got, fresh) || len(inner.AskedNames) != 1 {
		t.Errorf("answer %+v after %d runs, want %+v after one", got, len(inner.AskedNames), fresh)
	}
	if o, _ := check.Store().Get(nil, key); !o.Units[id] {
		t.Errorf("stored %+v, want the fresh pass", o)
	}
	if want := []string{"store miss [store named tests runs 1]"}; !reflect.DeepEqual(*lines, want) {
		t.Errorf("logged %q, want %q", *lines, want)
	}
}

// A green or red run by name stores the units of each name that gave some,
// in any package, its data sets too, and each unit's result as a units run
// does (Q88, #595): also a confirmation run's and another root's (#1592). An
// amber run stores no result. What the run showed of the build is stored
// apart from the results (#1077). A run that timed out or did not start
// stores nothing, whatever its output says.
func TestResultsStoresNames(t *testing.T) {
	t.Parallel()
	pa, qa, ax, ab := lang.UnitID{"p", "a"}, lang.UnitID{"q", "a"}, lang.UnitID{"p", "a/x"}, lang.UnitID{"p", "ab"}
	units := map[lang.UnitID]bool{pa: true, qa: false, ax: true, ab: true}
	each := map[string]outcomes.Outcome{
		"named a":         {Result: lang.Red, Units: map[lang.UnitID]bool{pa: true, qa: false, ax: true}},
		"named ab":        {Result: lang.Green, Units: map[lang.UnitID]bool{ab: true}},
		"whole-tests a":   outcome(pa, true),
		"whole-tests q a": outcome(qa, false),
		"whole-tests a/x": outcome(ax, true),
		"whole-tests ab":  outcome(ab, true),
	}
	builds := map[string]outcomes.Outcome{"builds": {Result: lang.Green, Units: map[lang.UnitID]bool{}}}
	keys := map[string]outcomes.Command{
		"builds":          argv("builds"),
		"named a":         argv("named", "a"),
		"named ab":        argv("named", "ab"),
		"named none":      argv("named", "none"),
		"whole-tests a":   argv("whole-tests", "p", "a"),
		"whole-tests q a": argv("whole-tests", "q", "a"),
		"whole-tests a/x": argv("whole-tests", "p", "a/x"),
		"whole-tests ab":  argv("whole-tests", "p", "ab"),
	}
	for _, tc := range []struct {
		name   string
		change func(*Check, *testrun.NamedQ)
		run    testrun.NamedA
		want   map[string]outcomes.Outcome
	}{
		{"a red run", nil, testrun.NamedA{Result: lang.Red, Units: units}, each},
		{"a confirmation run", func(c *Check, _ *testrun.NamedQ) { c.Confirm = true }, testrun.NamedA{Result: lang.Red, Units: units}, each},
		{"another root", func(_ *Check, q *testrun.NamedQ) { q.Root = "/elsewhere" }, testrun.NamedA{Result: lang.Red, Units: units}, each},
		{"an amber run", nil, testrun.NamedA{Result: lang.Amber, Cause: "panic", Units: units}, map[string]outcomes.Outcome{}},
		{"zero tests that built", nil, testrun.NamedA{Result: lang.Amber, Cause: "zero-tests", Builds: true}, builds},
		{"timed out", nil, testrun.NamedA{Result: lang.Green, Units: units, Builds: true, TimedOut: true}, map[string]outcomes.Outcome{}},
		{"not started", nil, testrun.NamedA{Result: lang.Green, Units: units, Builds: true, Problem: "no Docker"}, map[string]outcomes.Outcome{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			check, _ := checkOf(t)
			q := testrun.NamedQ{Root: check.Root, Files: map[string]string{"calc.toy": "sub\n"}, Names: []string{"a", "ab", "none"}}
			if tc.change != nil {
				tc.change(&check, &q)
			}

			Results{Inner: &testruntest.Results{NamedA: []testrun.NamedA{tc.run}}, Check: check}.Named(q)

			got := map[string]outcomes.Outcome{}
			for name, key := range keys {
				if o, ok := check.Store().Get(q.Files, key); ok {
					got[name] = o
				}
				if _, ok := check.Store().Get(nil, key); ok {
					t.Errorf("%s is stored for the tree without the files set", name)
				}
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("stored %v, want %v", got, tc.want)
			}
		})
	}
}
