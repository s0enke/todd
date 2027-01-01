package logfile

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/savedby"
)

// The line of each domain event of the packages refactor and result: its name
// and its fields, all of them, in their order (#1878). The line of the
// affected choice has the field of the clone only if it is known whose the
// picked map is.
func TestEventLineOfRefactorAndResult(t *testing.T) {
	for name, c := range map[string]struct {
		event domainevent.Event
		want  string
	}{
		"mutants missed since the last green": {
			domainevent.LostSinceHeld{Missed: 2, Held: 1},
			`["lost since held","missed",2,"held",1]`,
		},
		"the changed tests were judged": {
			domainevent.ChangedTestsSinceJudged{Tests: 3, LastGreenMapped: true, MapMs: 40, Took: 1500 * time.Millisecond, Cause: "test-weakened"},
			`["changed tests since","tests",3,"last_green_mapped",true,"map_ms",40,"ms",1500,"cause","test-weakened"]`,
		},
		"the declarations were judged": {
			domainevent.DeclarationsJudged{Mutants: 9, Settled: 4, Stored: 3, Runs: 2, Took: 1500 * time.Millisecond},
			`["declarations","mutants",9,"settled",4,"stored",3,"runs",2,"ms",1500]`,
		},
		"a proven map was saved": {
			domainevent.ProvenMapDecided{Gate: "open", Asked: 2, LastGreenUnits: 100, Ran: 3, Saved: true, Missing: 1},
			`["proven map","gate","open","asked",2,"last_green_units",100,"ran",3,"saved",true,"why","","missing",1]`,
		},
		"a proven map was not saved": {
			domainevent.ProvenMapDecided{Gate: "closed", Why: "gate-closed"},
			`["proven map","gate","closed","asked",0,"last_green_units",0,"ran",0,"saved",false,"why","gate-closed","missing",0]`,
		},
		"the units beside pre-existing failures ran again": {
			domainevent.RerunRan{Units: 4, Result: "red", Took: 1500 * time.Millisecond, Problem: "no docker"},
			`["rerun","units",4,"result","red","ms",1500,"problem","no docker"]`,
		},
		"a choice from a map of a known clone": {
			domainevent.AffectedUnitsChosen{Gate: "open", Picked: "proven", LastGreen: 5, Proven: []int{3, 2}, Clone: savedby.Other},
			`["affected choice","gate","open","picked","proven","last_green",5,"proven",[3,2],"clone","other"]`,
		},
		"a choice from a map of no known clone": {
			domainevent.AffectedUnitsChosen{Gate: "closed", Picked: "last-green", LastGreen: 5, Proven: []int{}},
			`["affected choice","gate","closed","picked","last-green","last_green",5,"proven",[]]`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			msg, args := EventLine(c.event)

			got, err := json.Marshal(append([]any{msg}, args...))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.want {
				t.Errorf("line %s\nwant %s", got, c.want)
			}
		})
	}
}
