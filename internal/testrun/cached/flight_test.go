package cached

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
	"testing/synctest"

	"golang.org/x/sync/singleflight"

	"github.com/s0enke/todd/internal/covcache"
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

func (s *sharedMaps) Nearest(root string, now covcache.Tree) (covcache.Cache, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.list.Nearest(root, now)
}

func (s *sharedMaps) Save(root string, c covcache.Cache) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.list.Save(root, c)
}

func (s *sharedMaps) Proven(string) []covcache.Cache { return nil }

// inFlight is an adapter of its own over run and store, as each asker gets
// one, with the questions in flight of its check.
func inFlight(run Runs, store Store, flight *singleflight.Group) Maps {
	return Maps{
		Inner:  run,
		Kept:   store,
		Flight: flight,
		Scan: func(q testrun.MapQ) (Scanned, string) {
			return Scanned{Now: covcache.Tree{Files: q.Files}}, ""
		},
		Log: func(string, ...any) {},
	}
}

// Two askers of the same question at once share one run and its answer, a
// problem too (#2067). Another question, another check, or no check at all
// is a run of its own.
func TestMapsRunsAQuestionInFlightOnce(t *testing.T) {
	question := func() testrun.MapQ { // equal, in maps and slices of its own
		return testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set", "g": "set"}, Also: []lang.Unit{{Package: "p", Test: "TestAdd"}}}
	}
	with := func(change func(q *testrun.MapQ)) testrun.MapQ {
		q := question()
		change(&q)
		return q
	}
	check := &singleflight.Group{}
	for _, c := range []struct {
		name          string
		second        testrun.MapQ
		flight, other *singleflight.Group
		problem       string
		runs          int
	}{
		{"the same question", question(), check, check, "", 1},
		{"a run with a problem", question(), check, check, "no map", 1},
		{"other files", with(func(q *testrun.MapQ) { q.Files["g"] = "other" }), check, check, "", 2},
		{"other units", with(func(q *testrun.MapQ) { q.Also[0].Test = "TestSub" }), check, check, "", 2},
		{"every unit", with(func(q *testrun.MapQ) { q.All = true }), check, check, "", 2},
		{"another root", with(func(q *testrun.MapQ) { q.Root = "/other" }), check, check, "", 2},
		{"another check", question(), check, &singleflight.Group{}, "", 2},
		{"outside a check", question(), nil, nil, "", 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				run, store := &heldRun{open: make(chan struct{}), problem: c.problem}, &sharedMaps{}
				var first, second testrun.MapA
				var askers sync.WaitGroup
				askers.Go(func() { first = inFlight(run, store, c.flight).Map(question()) })
				askers.Go(func() { second = inFlight(run, store, c.other).Map(c.second) })
				synctest.Wait() // each asker is in its run or waits for the other's
				close(run.open)
				askers.Wait()

				if run.runs != c.runs {
					t.Errorf("%d runs, want %d", run.runs, c.runs)
				}
				if same := reflect.DeepEqual(first, second); same != (c.runs == 1) {
					t.Errorf("answers %+v and %+v; want the same one: %v", first, second, c.runs == 1)
				}
				if first.Problem != c.problem || second.Problem != c.problem || first.TimedOut != (c.problem != "") {
					t.Errorf("problems %q and %q, timed out %v; want %q for both", first.Problem, second.Problem, first.TimedOut, c.problem)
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
