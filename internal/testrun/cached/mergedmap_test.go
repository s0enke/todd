package cached

import (
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// echoRun gives the results of units, whatever it is asked for, and keeps
// the names of the units each run was asked for, "every" for all.
type echoRun struct {
	units []lang.Unit
	asked [][]string
}

func (r *echoRun) Units(_ string, _ map[string]string, only []lang.Unit) testrun.MapA {
	asked := names(only)
	if only == nil {
		asked = []string{"every"}
	}
	r.asked = append(r.asked, asked)
	return testrun.MapA{Map: lang.CoverageMap{Units: r.units, Packages: packages}, Ran: r.units}
}

// A unit that the tree no longer has leaves the answer and the kept map: a
// deleted test without a run of its package (Q90), a renamed data set with
// the run of its test (#227), and a data set gone with a change outside the
// tests with the run of its package.
func TestMapsForgetsGoneUnits(t *testing.T) {
	withDiv := calc(1, "sub", "add", "old")
	withDiv.Files["p/calc_test.go"] = "add and div"
	withDiv.Tests["p/calc_test.go"] = covermap.TestFile{Tests: map[string]string{"TestAdd": "add", "TestDiv": "div"}}
	otherCode := calc(1, "sub", "add", "old")
	otherCode.Files["p/calc_test.go"] = "other cases"
	otherCode.Tests["p/calc_test.go"] = covermap.TestFile{NonTests: "cases", Tests: map[string]string{"TestAdd": "add"}}
	three := []lang.Unit{ran("TestAdd", 1), ran("TestSub", 5), ran("TestDiv", 9)}
	sets := []lang.Unit{ran("TestAdd/a", 1), ran("TestAdd/b", 1), oldQ}
	for _, c := range []struct {
		name      string
		from, now covermap.Tree
		before    []lang.Unit
		gives     []lang.Unit
		asked     [][]string
		want      []string
	}{
		{"a deleted test, nothing else stale", withDiv, was, three, nil,
			nil, []string{"p.TestAdd:1", "p.TestSub:5"}},
		{"a deleted test, a body changed", withDiv, calc(1, "sub2", "add", "old"), three, []lang.Unit{ran("TestSub", 5)},
			[][]string{{"p.TestSub:5"}}, []string{"p.TestAdd:1", "p.TestSub:5"}},
		{"a renamed data set", was, calc(1, "sub", "add2", "old"), sets, []lang.Unit{ran("TestAdd/a", 1), ran("TestAdd/c", 1)},
			[][]string{{"p.TestAdd"}}, []string{"q.TestOld", "p.TestAdd/a:1", "p.TestAdd/c:1"}},
		{"a data set gone with other code", was, otherCode, sets, []lang.Unit{ran("TestAdd/a", 1)},
			[][]string{{"p."}}, []string{"q.TestOld", "p.TestAdd/a:1"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			run := &echoRun{units: c.gives}
			store := &mapList{kept: []covermap.Taken{{Tree: c.from, Map: lang.CoverageMap{Units: c.before, Packages: packages}}}}
			m, _ := asking(c.now, run, store)

			a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}})

			if !reflect.DeepEqual(run.asked, c.asked) {
				t.Errorf("asked for %q, want %q", run.asked, c.asked)
			}
			for of, units := range map[string][]lang.Unit{"answer": a.Map.Units, "kept map": store.kept[0].Map.Units} {
				if got := names(units); a.Problem != "" || !slices.Equal(got, c.want) {
					t.Errorf("%s of %q, problem %q; want %q", of, got, a.Problem, c.want)
				}
			}
		})
	}
}

// The kept map stays on the lines of the code it maps (#211): after a run
// for add, which grew, the unit of sub is on the new lines of sub, so a later
// change of sub runs it again.
func TestMapsFollowsMovedLinesOverTwoRuns(t *testing.T) {
	store := &mapList{kept: []covermap.Taken{{Tree: was, Map: wasMap}}}
	for _, step := range []struct {
		now   covermap.Tree
		gives lang.Unit
		asked string
		want  []string
	}{
		{calc(8, "sub", "add2", "old"), ran("TestAdd", 8), "p.TestAdd:1", []string{"p.TestSub:12", "p.TestDiv:16", "q.TestOld", "p.TestAdd:8"}},
		{calc(8, "sub2", "add2", "old"), ran("TestSub", 12), "p.TestSub:12", []string{"p.TestDiv:16", "q.TestOld", "p.TestAdd:8", "p.TestSub:12"}},
	} {
		run := &echoRun{units: []lang.Unit{step.gives}}
		m, _ := asking(step.now, run, store)

		a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}})

		if want := [][]string{{step.asked}}; !reflect.DeepEqual(run.asked, want) {
			t.Errorf("asked for %q, want %q", run.asked, want)
		}
		if got := names(a.Map.Units); a.Problem != "" || !slices.Equal(got, step.want) {
			t.Errorf("map of %q, problem %q; want %q", got, a.Problem, step.want)
		}
	}
}

// Without a kept map every unit runs, also if the question names some (Q91):
// the results are those of all.
func TestMapsRunsEveryUnitBesideTheAskedWithoutAKeptMap(t *testing.T) {
	run := &echoRun{units: []lang.Unit{ran("TestAdd", 1), ran("TestSub", 5)}}
	m, _ := asking(was, run, &mapList{})

	a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Also: []lang.Unit{{Package: "p", Test: "TestSub"}}})

	if want := [][]string{{"every"}}; !reflect.DeepEqual(run.asked, want) {
		t.Errorf("asked for %q, want %q", run.asked, want)
	}
	if want := []string{"p.TestAdd:1", "p.TestSub:5"}; a.Problem != "" || !slices.Equal(names(a.Ran), want) || !slices.Equal(names(a.Map.Units), want) {
		t.Errorf("ran %q, map of %q, problem %q; want %q", names(a.Ran), names(a.Map.Units), a.Problem, want)
	}
}
