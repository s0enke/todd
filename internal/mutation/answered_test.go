package mutation

import (
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/testrun"
)

// The unmutated results of a mutant run's tests come from the test run port,
// asked on the tree of the check (#1789). If each test of the run has a pass
// with its time, the tests are checked and Q84's rule on their times gives
// the limits (#1790). Otherwise the answer cannot stand for the prepare run,
// and says why. A failure that no run of this tree gave is no result: the
// port is asked to run that test. A plain run of the failed tests alone
// decides on them (#118). A run of some tests looks only at those.
func TestAnswered(t *testing.T) {
	add := lang.Unit{Package: "m/calc", Test: "TestAdd", Elapsed: 3 * time.Second, CPU: time.Second}
	sub := lang.Unit{Package: "m/calc", Test: "TestSub", Elapsed: 4 * time.Second, CPU: 2 * time.Second}
	red := lang.Unit{Package: "m/calc", Test: "TestSub", Elapsed: 4 * time.Second, CPU: 2 * time.Second, Failed: true}
	untimed := lang.Unit{Package: "m/calc", Test: "TestSub", CPU: 2 * time.Second}
	set := lang.Unit{Package: "m/calc", Test: "TestSub/one", Elapsed: 5 * time.Second, CPU: 3 * time.Second}
	other := lang.Unit{Package: "m/other", Test: "TestSub", Elapsed: time.Hour, CPU: time.Hour, Failed: true}
	answer := func(ran []lang.Unit, units ...lang.Unit) testrun.MapA {
		return testrun.MapA{Map: lang.CoverageMap{Packages: map[string]string{"m/calc": "calc", "m/other": "other"}, Units: units}, Ran: ran}
	}
	tree := map[string]string{"calc/calc.toy": "x"}
	first := testrun.MapQ{Root: "/root", Files: tree}
	again := testrun.MapQ{Root: "/root", Files: tree, Also: []lang.Unit{red}}
	type plainA struct {
		r       lang.Result
		problem string
	}
	const fail = "todd: the tests of calc fail unmutated"
	const settled = "a test failed under coverage and passes plainly"
	both := unmutated{checked: true, limit: 24 * time.Second, cpu: 16 * time.Second}
	onlyAdd := unmutated{checked: true, limit: 16 * time.Second, cpu: 12 * time.Second}
	for _, tc := range []struct {
		name    string
		tests   []string // nil: every test
		answers []testrun.MapA
		asked   []testrun.MapQ
		plain   *plainA // nil: no plain run
		un      unmutated
		why     string
		problem string
	}{
		{"all pass", nil, []testrun.MapA{answer(nil, add, other, sub)}, []testrun.MapQ{first}, nil, both, "", ""},
		{"one ran and failed", nil, []testrun.MapA{answer([]lang.Unit{red}, add, red)}, []testrun.MapQ{first}, &plainA{lang.Red, ""}, unmutated{}, "", fail},
		{"one ran and failed, no plain result", nil, []testrun.MapA{answer([]lang.Unit{red}, add, red)}, []testrun.MapQ{first}, &plainA{lang.Amber, ""}, unmutated{}, "", fail},
		{"one ran and failed, passes plainly", nil, []testrun.MapA{answer([]lang.Unit{red}, add, red)}, []testrun.MapQ{first}, &plainA{lang.Green, ""}, unmutated{}, settled, ""},
		{"one ran and failed, no plain run", nil, []testrun.MapA{answer([]lang.Unit{red}, add, red)}, []testrun.MapQ{first}, &plainA{lang.Amber, "no shadow"}, unmutated{}, "", "no shadow"},
		{"one failed before and passes now", nil, []testrun.MapA{answer([]lang.Unit{add, other}, add, red, other), answer([]lang.Unit{sub}, add, sub, other)}, []testrun.MapQ{first, again}, nil, both, "", ""},
		{"one failed before and fails now", nil, []testrun.MapA{answer(nil, add, red), answer([]lang.Unit{red}, add, red)}, []testrun.MapQ{first, again}, &plainA{lang.Red, ""}, unmutated{}, "", fail},
		{"one has no CPU time", nil, []testrun.MapA{answer(nil, add, lang.Unit{Package: "m/calc", Test: "TestSub", Elapsed: 4 * time.Second})}, []testrun.MapQ{first}, nil, unmutated{checked: true, limit: 24 * time.Second}, "", ""},
		{"one has no time", nil, []testrun.MapA{answer(nil, add, untimed)}, []testrun.MapQ{first}, nil, unmutated{cpu: 16 * time.Second}, "a test has no time in the answer", ""},
		{"no map", nil, []testrun.MapA{{Problem: "exit 1"}}, []testrun.MapQ{first}, nil, unmutated{}, "no map: exit 1", ""},
		{"a map with a problem", nil, []testrun.MapA{{Map: answer(nil, add).Map, Problem: "timeout"}}, []testrun.MapQ{first}, nil, unmutated{}, "no map: timeout", ""},
		{"no map of the run again", nil, []testrun.MapA{answer(nil, add, red), {Problem: "exit 1"}}, []testrun.MapQ{first, again}, nil, unmutated{}, "no map: exit 1", ""},
		{"no unit of the package", nil, []testrun.MapA{answer(nil, other)}, []testrun.MapQ{first}, nil, unmutated{}, "no test of calc in the answer", ""},
		{"some tests, another is red", []string{"TestAdd"}, []testrun.MapA{answer(nil, add, red)}, []testrun.MapQ{first}, nil, onlyAdd, "", ""},
		{"some tests, one ran and failed", []string{"TestAdd", "TestSub"}, []testrun.MapA{answer([]lang.Unit{red}, add, red)}, []testrun.MapQ{first}, &plainA{lang.Red, ""}, unmutated{}, "", fail},
		{"some tests, one of them unknown", []string{"TestAdd", "TestNew"}, []testrun.MapA{answer(nil, add, sub)}, []testrun.MapQ{first}, nil, unmutated{cpu: 12 * time.Second}, "no result of TestNew in the answer", ""},
		{"a test by its data sets", []string{"TestSub"}, []testrun.MapA{answer(nil, add, set)}, []testrun.MapQ{first}, nil, unmutated{checked: true, limit: 20 * time.Second, cpu: 16 * time.Second}, "", ""},
		{"a data set by its own name", []string{"TestSub/one"}, []testrun.MapA{answer(nil, red, set)}, []testrun.MapQ{first}, nil, unmutated{checked: true, limit: 20 * time.Second, cpu: 16 * time.Second}, "", ""},
		{"no test", []string{}, []testrun.MapA{answer(nil, add)}, []testrun.MapQ{first}, nil, unmutated{}, "no test of calc in the answer", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := &answersInTurn{answers: tc.answers}
			var ran [][]lang.Unit
			plain := func(units []lang.Unit) (lang.Result, string) {
				ran = append(ran, units)
				if tc.plain == nil {
					return lang.Green, ""
				}
				return tc.plain.r, tc.plain.problem
			}

			un, why, problem := answered(plain, m, toy.Toy{}, "/root", tree, "calc", tc.tests)

			if !reflect.DeepEqual(un, tc.un) || why != tc.why || problem != tc.problem {
				t.Errorf("got %+v, why %q, problem %q; want %+v, %q, %q", un, why, problem, tc.un, tc.why, tc.problem)
			}
			var want [][]lang.Unit
			if tc.plain != nil {
				want = [][]lang.Unit{{red}}
			}
			if !reflect.DeepEqual(ran, want) {
				t.Errorf("ran plainly %+v, want %+v", ran, want)
			}
			if !reflect.DeepEqual(m.asked, tc.asked) {
				t.Errorf("asked %+v, want %+v", m.asked, tc.asked)
			}
		})
	}
}
