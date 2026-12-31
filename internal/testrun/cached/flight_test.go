package cached

import (
	"fmt"
	"reflect"
	"slices"
	"sync"
	"testing"
	"testing/synctest"

	"golang.org/x/sync/singleflight"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// heldRun ends no run before open is closed. The answer of each run names
// it, or is problem if that is set.
type heldRun struct {
	open    chan struct{}
	problem string
	mu      sync.Mutex
	runs    int
}

func (r *heldRun) Units(string, map[string]string, []lang.Unit) testrun.MapA {
	r.mu.Lock()
	r.runs++
	units := []lang.Unit{ran(fmt.Sprint("TestOfRun", r.runs), 1)}
	r.mu.Unlock()
	<-r.open
	if r.problem != "" {
		return testrun.MapA{Problem: r.problem, TimedOut: true, Cause: "timeout"}
	}
	return testrun.MapA{Map: lang.CoverageMap{Units: units, Packages: packages}, Ran: units}
}

// sharedMaps is mapList for askers at once.
type sharedMaps struct {
	mu   sync.Mutex
	list mapList
}

func (s *sharedMaps) Nearest(root string, now covermap.Tree) (covermap.Taken, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.list.Nearest(root, now)
}

func (s *sharedMaps) Save(root string, c covermap.Taken) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.list.Save(root, c)
}

func (s *sharedMaps) NearestProven(string, covermap.Tree) []covermap.Taken { return nil }

// inFlight is an adapter of its own over run and store, as each asker gets
// one, with the questions in flight of its check.
func inFlight(run Runs, store Store, flight *singleflight.Group) Maps {
	return Maps{
		Inner:  run,
		Kept:   store,
		Flight: flight,
		Scan: func(q testrun.MapQ) (Scanned, string) {
			return Scanned{Now: covermap.Tree{Files: q.Files}}, ""
		},
		Log: func(string, ...any) {},
	}
}

// Two askers of the same question of the same scanned tree at once share one
// run and its answer, a problem too (#2067). Another question, another tree
// (a file changed on disk between the two scans, or another environment),
// another check, or no check at all is a run of its own.
func TestMapsRunsAQuestionInFlightOnce(t *testing.T) {
	question := func() testrun.MapQ { // equal, in maps and slices of its own
		return testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set", "g": "set"}, Also: []lang.Unit{{Package: "p", Test: "TestAdd"}}}
	}
	with := func(change func(q *testrun.MapQ)) testrun.MapQ {
		q := question()
		change(&q)
		return q
	}
	scanned := func() covermap.Tree { // onDisk is a file the question does not set
		return covermap.Tree{Files: map[string]string{"f": "hash", "g": "hash", "onDisk": "hash"}, Environment: "go"}
	}
	check := &singleflight.Group{}
	for _, c := range []struct {
		name          string
		second        testrun.MapQ
		tree          covermap.Tree // the second asker's
		flight, other *singleflight.Group
		problem       string
		runs          int
	}{
		{"the same question", question(), scanned(), check, check, "", 1},
		{"a run with a problem", question(), scanned(), check, check, "no map", 1},
		{"other files", with(func(q *testrun.MapQ) { q.Files["g"] = "other" }), scanned(), check, check, "", 2},
		{"other units", with(func(q *testrun.MapQ) { q.Also[0].Test = "TestSub" }), scanned(), check, check, "", 2},
		{"a unit of another package", with(func(q *testrun.MapQ) { q.Also[0].Package = "q" }), scanned(), check, check, "", 2},
		{"every unit", with(func(q *testrun.MapQ) { q.All = true }), scanned(), check, check, "", 2},
		{"another root", with(func(q *testrun.MapQ) { q.Root = "/other" }), scanned(), check, check, "", 2},
		{"another scanned tree", question(), covermap.Tree{Files: map[string]string{"f": "hash", "g": "hash", "onDisk": "other"}, Environment: "go"}, check, check, "", 2},
		{"another environment", question(), covermap.Tree{Files: scanned().Files, Environment: "other"}, check, check, "", 2},
		{"another check", question(), scanned(), check, &singleflight.Group{}, "", 2},
		{"outside a check", question(), scanned(), nil, nil, "", 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				run, store := &heldRun{open: make(chan struct{}), problem: c.problem}, &sharedMaps{}
				asker := func(flight *singleflight.Group, now covermap.Tree) Maps {
					m := inFlight(run, store, flight)
					m.Scan = func(testrun.MapQ) (Scanned, string) { return Scanned{Now: now}, "" }
					return m
				}
				var first, second testrun.MapA
				var askers sync.WaitGroup
				askers.Go(func() { first = asker(c.flight, scanned()).Map(question()) })
				askers.Go(func() { second = asker(c.other, c.tree).Map(c.second) })
				synctest.Wait() // each asker is in its run or waits for the other's
				close(run.open)
				askers.Wait()

				if run.runs != c.runs {
					t.Errorf("%d runs, want %d", run.runs, c.runs)
				}
				answer := func(test string) testrun.MapA {
					if c.problem != "" {
						return testrun.MapA{Problem: c.problem, TimedOut: true, Cause: "timeout"}
					}
					units := []lang.Unit{ran(test, 1)}
					return testrun.MapA{Map: lang.CoverageMap{Units: units, Packages: packages}, Ran: units}
				}
				got := []testrun.MapA{first, second}
				want := []testrun.MapA{answer("TestOfRun1"), answer("TestOfRun1")}
				if c.runs == 2 { // either asker's run may be the first
					want[1] = answer("TestOfRun2")
					if reflect.DeepEqual(first, want[1]) {
						slices.Reverse(want)
					}
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("got %+v, want %+v", got, want)
				}
			})
		})
	}
}

// Two askers at once whose units differ only in what a kept map recorded of
// them, such as their blocks, their times and the files they read, share one
// run: a run reads only a unit's package and test (#2101).
func TestMapsRunsUnitsInFlightOnceWhateverTheirRecord(t *testing.T) {
	recorded := func() lang.Unit { // equal, with a read record of its own
		return lang.Unit{Package: "p", Test: "TestAdd", Ran: []lang.Block{{File: "f", From: 1, To: 2}}, Elapsed: 1, CPU: 1, Read: &lang.Reads{Files: []string{"f"}}}
	}
	with := func(change func(u *lang.Unit)) lang.Unit {
		u := recorded()
		change(&u)
		return u
	}
	for _, c := range []struct {
		name   string
		second lang.Unit
	}{
		{"an equal read record", recorded()},
		{"another read record", with(func(u *lang.Unit) { u.Read.Files[0] = "g" })},
		{"other blocks", with(func(u *lang.Unit) { u.Ran[0].To = 3 })},
		{"other times", with(func(u *lang.Unit) { u.Elapsed, u.CPU = 2, 2 })},
		{"a failure", with(func(u *lang.Unit) { u.Failed = true })},
		{"no record", lang.Unit{Package: "p", Test: "TestAdd"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				run, store, check := &heldRun{open: make(chan struct{})}, &sharedMaps{}, &singleflight.Group{}
				var askers sync.WaitGroup
				for _, u := range []lang.Unit{recorded(), c.second} {
					q := testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Also: []lang.Unit{u}}
					askers.Go(func() { inFlight(run, store, check).Map(q) })
				}
				synctest.Wait() // each asker is in its run or waits for the other's
				close(run.open)
				askers.Wait()

				if run.runs != 1 {
					t.Errorf("%d runs, want 1", run.runs)
				}
			})
		})
	}
}

// Nothing of a question is remembered once its run has ended (#2067): asked
// again, the answer is from the stored map, and every unit runs again if
// all are asked for.
func TestMapsForgetsAQuestionThatHasLanded(t *testing.T) {
	run, store, check := &heldRun{open: make(chan struct{})}, &sharedMaps{}, &singleflight.Group{}
	close(run.open)
	m := inFlight(run, store, check)
	q := testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}}

	first, again := m.Map(q), m.Map(q)

	if len(first.Ran) != 1 || again.Problem != "" || again.Ran != nil || !reflect.DeepEqual(names(again.Map.Units), []string{"p.TestOfRun1:1"}) {
		t.Errorf("got %+v, then %+v; want a run, then its stored map", first, again)
	}
	q.All = true
	if m.Map(q); run.runs != 2 {
		t.Errorf("%d runs after every unit was asked for, want 2", run.runs)
	}
	if m.Map(q); run.runs != 3 {
		t.Errorf("%d runs after every unit was asked for again, want 3", run.runs)
	}
}
