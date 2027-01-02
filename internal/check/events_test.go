package check

import (
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The events of a check come back beside its verdict, in their order, and
// the listener that was set before hears each of them too (#1874). An event
// that comes after the answer, from work that a deadline left behind, does
// not change the answer.
func TestRecordedReturnsTheEventsOfTheCheck(t *testing.T) {
	first, second := domainevent.MutantNeededPassTwo{ID: "m1"}, domainevent.CoverageMapRan{Units: 2}
	late := domainevent.MutantNeededPassTwo{ID: "late"}
	var before domaineventtest.Memory
	var left runner.Config // of the work left behind

	v, events := recorded(runner.Config{Exec: runner.Exec{Events: &before}}, func(c runner.Config) judge.Verdict {
		left = c
		c.Emit(first)
		c.Emit(second)
		return judge.Allow("red")
	})
	left.Emit(late)

	if v.Cause != "red" {
		t.Errorf("verdict %+v, want the one of the check", v)
	}
	if want := []domainevent.Event{first, second}; !reflect.DeepEqual(events, want) {
		t.Errorf("events %v, want %v", events, want)
	}
	if got, want := before.Events(), []domainevent.Event{first, second, late}; !reflect.DeepEqual(got, want) {
		t.Errorf("the listener before heard %v, want %v", got, want)
	}
}

// A check that nobody listened to before returns its events too.
func TestRecordedNeedsNoListener(t *testing.T) {
	event := domainevent.MutantNeededPassTwo{ID: "m1"}

	_, events := recorded(runner.Config{}, func(c runner.Config) judge.Verdict {
		c.Emit(event)
		return judge.Allow("red")
	})

	if want := []domainevent.Event{event}; !reflect.DeepEqual(events, want) {
		t.Errorf("events %v, want %v", events, want)
	}
}

// stuckListener holds the check at its first map run until release closes,
// and then ends the goroutine of the check.
type stuckListener struct{ stuck, release chan struct{} }

func (s stuckListener) Hear(_ domainevent.Origin, e domainevent.Event) {
	if _, ok := e.(domainevent.CoverageMapRan); !ok {
		return
	}
	close(s.stuck)
	<-s.release
	runtime.Goexit()
}

// A check that its deadline stops returns the events so far (#1874): here
// the first map run. The fake timer fires when the check is stuck there.
func TestCheckEventsAtTheBackstopReturnsTheEventsSoFar(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	root := fixture.Committed(t, map[string]string{"calc.toy": toyTreeAdd("$1 + $2"), "calc_test.toy": bashWriteFiles["calc_test.toy"]})
	l := stuckListener{make(chan struct{}), make(chan struct{})}
	t.Cleanup(func() { close(l.release) })
	c := runner.ConfigFrom([]string{"TODD_DEADLINE=1h"})
	c.Events = l
	c.After = func(time.Duration) <-chan time.Time {
		fire := make(chan time.Time, 1)
		go func() {
			<-l.stuck
			fire <- time.Now()
		}()
		return fire
	}

	v, events := CheckEvents(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", toyTreeAdd("$1 * $2"))

	if v.Cause != "todd-error" || !strings.Contains(v.Reason, "TODD_DEADLINE") {
		t.Errorf("got %+v, want the deadline deny", v)
	}
	if n := mapRunsIn(events); n != 1 {
		t.Errorf("events %v: %d map runs, want the first one", events, n)
	}
}

// mapRunsIn is how many of events are a CoverageMapRan.
func mapRunsIn(events []domainevent.Event) (n int) {
	for _, e := range events {
		if _, ok := e.(domainevent.CoverageMapRan); ok {
			n++
		}
	}
	return n
}

// A check that is denied before it starts has one event: its end (#1877).
func TestCheckEventsOfNoProjectAreOnlyItsEnd(t *testing.T) {
	v, events := CheckEvents(runwire.Broker, runwire.Kept, git.Adapter{}, nil, runner.Config{}, t.TempDir(), "calc.toy", "")

	if v.Cause != "todd-error" || len(events) != 1 {
		t.Fatalf("got %+v and events %v, want a todd-error and one event", v, events)
	}
	ended, _ := events[0].(domainevent.CheckEnded)
	if ended.Took <= 0 {
		t.Errorf("the check took %v, want more than 0: a check takes time", ended.Took)
	}
	ended.Took = 0 // another time in each run
	if want := (domainevent.CheckEnded{File: "calc.toy", Verdict: "deny", Cause: "todd-error"}); ended != want {
		t.Errorf("event %+v, want %+v", events[0], want)
	}
}

// A Bash call judged as a Write returns the events of its check: those that
// the listener on its config heard, but for the last one, the judged bracket
// (#1874). At least one is a map run.
func TestJudgeBashOfAWriteReturnsTheEventsOfItsCheck(t *testing.T) {
	red := bashWriteFiles["calc_test.toy"] + "test_sub() {\n\t[ \"$(add 5 -3)\" = 3 ]\n}\n"
	s := judgeBashRun(t, func(root string) { fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), red) })
	conf := runner.LoadConfig()
	heard := hear(&conf)

	got := JudgeBash(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, s.Root, s, "call")

	all := heard.Events()
	if len(all) == 0 || !reflect.DeepEqual(got.Events, all[:len(all)-1]) {
		t.Errorf("events %v, want those heard but for the last one: %v", got.Events, all)
	}
	if mapRunsIn(got.Events) == 0 {
		t.Errorf("events %v, want at least one map run", got.Events)
	}
}
