package logfile

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/savedby"
)

// The lines of the caching adapter, of the map of the last green and of a
// start keep the names and the fields that they had before their events
// (#2357).
func TestEventLineOfTheCachingAdapterAndTheStart(t *testing.T) {
	for _, tc := range []struct {
		name  string
		event domainevent.Event
		want  string
	}{
		{
			"a miss of tests",
			domainevent.StoreMissOfTests{Store: "named tests", Runs: 2},
			`["store miss","store","named tests","runs",2]`,
		},
		{
			"an unknown order",
			domainevent.OrderUnknown{Reason: "no order kept", Packages: []string{"a", "b"}},
			`["order unknown","reason","no order kept","packages",["a","b"]]`,
		},
		{
			"a refresh from the map of another clone",
			domainevent.MapRefreshed{Took: 1500 * time.Millisecond, Gate: "open", Picked: "proven", Kept: 7, Proven: []int{3, 9}, Clone: savedby.Other},
			`["map refresh","ms",1500,"gate","open","picked","proven","kept",7,"proven",[3,9],"clone","other"]`,
		},
		{
			"a refresh from a map saved without a clone",
			domainevent.MapRefreshed{Took: time.Millisecond, Gate: "closed", Picked: "kept", Kept: 1, Proven: []int{}},
			`["map refresh","ms",1,"gate","closed","picked","kept","kept",1,"proven",[]]`,
		},
		{
			"a map of the last green that was behind",
			domainevent.LastGreenMappedAgain{File: "calc_test.toy", Took: 2 * time.Second},
			`["last green map behind","file","calc_test.toy","ms",2000]`,
		},
		{
			"a start",
			domainevent.StartRan{Result: "red", Cause: "no record", Units: 2, Saved: true, Took: 30 * time.Millisecond},
			`["start","result","red","cause","no record","units",2,"saved",true,"ms",30]`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			msg, args := EventLine(tc.event)

			got, err := json.Marshal(append([]any{msg}, args...))

			if err != nil || string(got) != tc.want {
				t.Errorf("line %s, error %v; want %s", got, err, tc.want)
			}
		})
	}
}
