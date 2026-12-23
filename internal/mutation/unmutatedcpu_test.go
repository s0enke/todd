package mutation

import (
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/testrun"
)

// answersInTurn is a test run port that gives its answers in their order
// and keeps the questions.
type answersInTurn struct {
	answers []testrun.MapA
	asked   []testrun.MapQ
}

func (m *answersInTurn) Map(q testrun.MapQ) testrun.MapA {
	m.asked = append(m.asked, q)
	return m.answers[len(m.asked)-1]
}

// The unmutated results of a package's tests come from the test run port,
// asked on the tree of the check (#1789). Q84's rule on their CPU times is
// the CPU limit; one failed result is the problem. A failure that no run of
// this tree gave is no result: the port is asked to run that test. A plain
// run of the failed tests alone decides on them (#118).
func TestUnmutatedCPU(t *testing.T) {
	add := lang.Unit{Package: "m/calc", Test: "TestAdd", CPU: time.Second}
	sub := lang.Unit{Package: "m/calc", Test: "TestSub", CPU: 2 * time.Second}
	red := lang.Unit{Package: "m/calc", Test: "TestSub", CPU: 2 * time.Second, Failed: true}
	other := lang.Unit{Package: "m/other", Test: "TestSub", CPU: time.Hour, Failed: true}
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
	for _, tc := range []struct {
		name    string
		answers []testrun.MapA
		asked   []testrun.MapQ
		plain   *plainA // nil: no plain run
		cpu     time.Duration
		problem string
	}{
		{"all pass", []testrun.MapA{answer(nil, add, other, sub)}, []testrun.MapQ{first}, nil, 16 * time.Second, ""},
		{"one ran and failed", []testrun.MapA{answer([]lang.Unit{red}, add, red)}, []testrun.MapQ{first}, &plainA{lang.Red, ""}, 0, fail},
		{"one ran and failed, no plain result", []testrun.MapA{answer([]lang.Unit{red}, add, red)}, []testrun.MapQ{first}, &plainA{lang.Amber, ""}, 0, fail},
		{"one ran and failed, passes plainly", []testrun.MapA{answer([]lang.Unit{red}, add, red)}, []testrun.MapQ{first}, &plainA{lang.Green, ""}, 0, ""},
		{"one ran and failed, no plain run", []testrun.MapA{answer([]lang.Unit{red}, add, red)}, []testrun.MapQ{first}, &plainA{lang.Amber, "no shadow"}, 0, "no shadow"},
		{"one failed before and passes now", []testrun.MapA{answer([]lang.Unit{add, other}, add, red, other), answer([]lang.Unit{sub}, add, sub, other)}, []testrun.MapQ{first, again}, nil, 16 * time.Second, ""},
		{"one failed before and fails now", []testrun.MapA{answer(nil, add, red), answer([]lang.Unit{red}, add, red)}, []testrun.MapQ{first, again}, &plainA{lang.Red, ""}, 0, fail},
		{"one has no CPU time", []testrun.MapA{answer(nil, add, lang.Unit{Package: "m/calc", Test: "TestSub"})}, []testrun.MapQ{first}, nil, 0, ""},
		{"no map", []testrun.MapA{{Problem: "no map"}}, []testrun.MapQ{first}, nil, 0, ""},
		{"a map with a problem", []testrun.MapA{{Map: answer(nil, add).Map, Problem: "timeout"}}, []testrun.MapQ{first}, nil, 0, ""},
		{"no map of the run again", []testrun.MapA{answer(nil, add, red), {Problem: "no map"}}, []testrun.MapQ{first, again}, nil, 0, ""},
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

			cpu, problem := unmutatedCPU(plain, m, toy.Toy{}, "/root", tree, "calc")

			if cpu != tc.cpu || problem != tc.problem {
				t.Errorf("got %v, problem %q; want %v, %q", cpu, problem, tc.cpu, tc.problem)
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
