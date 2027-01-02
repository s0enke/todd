package runner

import (
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// Outcomes wires the store of the check over the real run (#1595): the first
// check of a tree runs the units, the second one takes that run. Another root
// takes nothing (#1295). The events show the command with its real limit.
func TestOutcomesTakesTheRunOfAnEarlierCheck(t *testing.T) {
	files := map[string]string{"calc.toy": "add() {\n\techo 1\n}\n"}
	root, other := fixture.Committed(t, files), fixture.Committed(t, files)
	l, cache := wholeKeyed{}, t.TempDir()
	argv := []string{"sh", "-c", "echo pass test_p", "every", "1m0s"}
	for _, check := range []struct {
		name, in string
		stored   bool
		events   []domainevent.Event
	}{
		{"the first check", root, false, []domainevent.Event{domainevent.StoreMissOfRun{Store: "units run", Argv: argv}}},
		{"the second check", root, true, []domainevent.Event{domainevent.StoredRunTaken{Argv: argv}}},
		{"another root", other, false, nil},
	} {
		var heard domaineventtest.Memory
		c := ConfigFrom(nil)
		c.Cache, c.TestTimeout, c.Events = cache, time.Minute, &heard
		c.Outcomes = &OutcomeCache{Lang: l, Root: root}

		a := Outcomes(git.Adapter{}, l, c).Outcome(testrun.OutcomeQ{Root: check.in, Units: []lang.Unit{{Package: ".", Test: "test_p"}}})

		if want := (testrun.OutcomeA{Result: lang.Green, Units: map[lang.UnitID]bool{{".", "test_p"}: true}, Stored: check.stored}); !reflect.DeepEqual(a, want) {
			t.Errorf("%s: got %+v; want %+v", check.name, a, want)
		}
		var events []domainevent.Event // of the stored runs: the stored tests of the run have events too
		for _, e := range heard.Events() {
			switch e := e.(type) {
			case domainevent.StoreMissOfRun:
				events = append(events, e)
			case domainevent.StoredRunTaken:
				events = append(events, domainevent.StoredRunTaken{Argv: e.Argv}) // TestAStoredRunSaysWhoseItIs pins the clone
			}
		}
		if !reflect.DeepEqual(events, check.events) {
			t.Errorf("%s: events %+v; want %+v", check.name, events, check.events)
		}
	}
}
