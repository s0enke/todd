package cached

import (
	"maps"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// Results takes the stored result of each unit asked for and asks its inner
// adapter for the rest only (Q88, #594), for nothing if each has one. It
// stores what that run gave, nothing of an amber run, and gives one answer: a
// failed unit makes it red, stored or run. A rest that gives zero tests is
// gone (Q88): the stored results decide. First-pass units have no stored
// result (#418): they run also when each unit has one.
func TestResultsRunsOnlyWhatIsNotStored(t *testing.T) {
	t.Parallel()
	a, b, c, ax := lang.UnitID{"p", "a"}, lang.UnitID{"p", "b"}, lang.UnitID{"p", "c"}, lang.UnitID{"p", "a/x"}
	type results = map[lang.UnitID]bool
	first := []lang.Unit{{Package: "q"}}
	none := testrun.UnitsA{Problem: "not to be asked"}
	for _, tc := range []struct {
		name   string
		stored results
		q      testrun.UnitsQ // of the check's root
		run    testrun.UnitsA
		asked  []testrun.UnitsQ // of the check's root
		want   testrun.UnitsA
		after  results // of the stored results of a, b, c and a/x
	}{
		{"none stored", nil, testrun.UnitsQ{Units: unitsOf("p", "a", "b")},
			testrun.UnitsA{Result: lang.Red, Cause: "", Results: results{a: true, b: false}},
			[]testrun.UnitsQ{{Units: unitsOf("p", "a", "b")}},
			testrun.UnitsA{Result: lang.Red, Results: results{a: true, b: false}},
			results{a: true, b: false}},
		{"none stored, zero tests", nil, testrun.UnitsQ{Units: unitsOf("p", "a")},
			testrun.UnitsA{Result: lang.Amber, Cause: "zero-tests"},
			[]testrun.UnitsQ{{Units: unitsOf("p", "a")}},
			testrun.UnitsA{Result: lang.Amber, Cause: "zero-tests"},
			results{}},
		{"each stored", results{a: true, b: true}, testrun.UnitsQ{Units: unitsOf("p", "a", "b")},
			none, nil,
			testrun.UnitsA{Result: lang.Green, Results: results{a: true, b: true}},
			results{a: true, b: true}},
		{"each stored, one red", results{a: true, b: false}, testrun.UnitsQ{Units: unitsOf("p", "a", "b")},
			none, nil,
			testrun.UnitsA{Result: lang.Red, Results: results{a: true, b: false}},
			results{a: true, b: false}},
		{"each stored, an empty list of first-pass units", results{a: true}, testrun.UnitsQ{Units: unitsOf("p", "a"), First: []lang.Unit{}},
			none, nil,
			testrun.UnitsA{Result: lang.Green, Results: results{a: true}},
			results{a: true}},
		{"each stored, first-pass units", results{a: true}, testrun.UnitsQ{Units: unitsOf("p", "a"), First: first},
			testrun.UnitsA{Result: lang.Green, Results: results{{"q", "z"}: true}},
			[]testrun.UnitsQ{{Units: unitsOf("p"), First: first}},
			testrun.UnitsA{Result: lang.Green, Results: results{a: true, {"q", "z"}: true}},
			results{a: true}},
		{"a part stored", results{a: true}, testrun.UnitsQ{Units: unitsOf("p", "a", "c"), Files: map[string]string{}, Dir: "/copy"},
			testrun.UnitsA{Result: lang.Green, Results: results{c: true}},
			[]testrun.UnitsQ{{Units: unitsOf("p", "c"), Files: map[string]string{}, Dir: "/copy"}},
			testrun.UnitsA{Result: lang.Green, Results: results{a: true, c: true}},
			results{a: true, c: true}},
		{"a part stored, red, and a green run", results{a: false}, testrun.UnitsQ{Units: unitsOf("p", "a", "c")},
			testrun.UnitsA{Result: lang.Green, Results: results{c: true}},
			[]testrun.UnitsQ{{Units: unitsOf("p", "c")}},
			testrun.UnitsA{Result: lang.Red, Results: results{a: false, c: true}},
			results{a: false, c: true}},
		{"a part stored, and a red run that gives the stored unit too", results{a: true}, testrun.UnitsQ{Units: unitsOf("p", "a", "c")},
			testrun.UnitsA{Result: lang.Red, Results: results{a: false, c: true}},
			[]testrun.UnitsQ{{Units: unitsOf("p", "c")}},
			testrun.UnitsA{Result: lang.Red, Results: results{a: false, c: true}},
			results{a: false, c: true}},
		{"a part stored, and an amber run", results{a: true}, testrun.UnitsQ{Units: unitsOf("p", "a", "c")},
			testrun.UnitsA{Result: lang.Amber, Cause: "panic", Results: results{c: false}},
			[]testrun.UnitsQ{{Units: unitsOf("p", "c")}},
			testrun.UnitsA{Result: lang.Amber, Cause: "panic", Results: results{a: true, c: false}},
			results{a: true}},
		{"a part stored, and the rest gone", results{a: true}, testrun.UnitsQ{Units: unitsOf("p", "a", "c")},
			testrun.UnitsA{Result: lang.Amber, Cause: "zero-tests"},
			[]testrun.UnitsQ{{Units: unitsOf("p", "c")}},
			testrun.UnitsA{Result: lang.Green, Results: results{a: true}},
			results{a: true}},
		{"a part stored, and a run that did not start", results{a: true}, testrun.UnitsQ{Units: unitsOf("p", "a", "c")},
			testrun.UnitsA{Problem: "no Docker"},
			[]testrun.UnitsQ{{Units: unitsOf("p", "c")}},
			testrun.UnitsA{Results: results{a: true}, Problem: "no Docker"},
			results{a: true}},
		{"a data set stored, and a run of its test alone", results{ax: true}, testrun.UnitsQ{Units: unitsOf("p", "a/x", "a")},
			testrun.UnitsA{Result: lang.Green, Results: results{a: true}},
			[]testrun.UnitsQ{{Units: unitsOf("p", "a")}},
			testrun.UnitsA{Result: lang.Green, Results: results{ax: true, a: true}},
			results{ax: true, a: true}},
		{"a timed run", results{a: true}, testrun.UnitsQ{Units: unitsOf("p", "a"), Timed: true},
			testrun.UnitsA{Result: lang.Red, Results: results{a: false}},
			[]testrun.UnitsQ{{Units: unitsOf("p", "a"), Timed: true}},
			testrun.UnitsA{Result: lang.Red, Results: results{a: false}},
			results{a: true}},
		{"no unit", nil, testrun.UnitsQ{Units: unitsOf("p")},
			testrun.UnitsA{Result: lang.Amber, Cause: "zero-tests"},
			[]testrun.UnitsQ{{Units: unitsOf("p")}},
			testrun.UnitsA{Result: lang.Amber, Cause: "zero-tests"},
			results{}},
		{"every unit", results{a: true}, testrun.UnitsQ{},
			testrun.UnitsA{Result: lang.Green, Results: results{a: true, b: true}},
			[]testrun.UnitsQ{{}},
			testrun.UnitsA{Result: lang.Green, Results: results{a: true, b: true}},
			results{a: true, b: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			check, _ := checkOf(t)
			check.Put(testrun.UnitsQ{Root: check.Root}, testrun.UnitsA{Results: tc.stored})
			inner := &testruntest.Results{A: tc.run}
			tc.q.Root = check.Root
			for i := range tc.asked {
				tc.asked[i].Root = check.Root
			}

			got := Results{Inner: inner, Check: check}.Units(tc.q)

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("answer %+v, want %+v", got, tc.want)
			}
			if !reflect.DeepEqual(inner.Asked, tc.asked) {
				t.Errorf("asked %+v, want %+v", inner.Asked, tc.asked)
			}
			if after, _ := check.Take(testrun.UnitsQ{Root: check.Root, Units: unitsOf("p", "a", "b", "c", "a/x")}); !maps.Equal(after, tc.after) {
				t.Errorf("stored after it: %v, want %v", after, tc.after)
			}
		})
	}
}
