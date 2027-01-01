package logfile

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
)

// The line of each domain event of the check: its name and its fields, all
// of them, in their order (#1877).
func TestEventLineOfTheCheck(t *testing.T) {
	for name, c := range map[string]struct {
		event domainevent.Event
		want  string
	}{
		"a check started": {
			domainevent.CheckStarted{File: "calc.go", Root: "/calc"},
			`["check start","file","calc.go","root","/calc"]`,
		},
		"a check ended": {
			domainevent.CheckEnded{File: "calc.go", Verdict: "deny", Cause: "no-red", Took: 1500 * time.Millisecond, MutantsOff: true, BindingsLoads: 2, BindingsTook: 3 * time.Second},
			`["check","file","calc.go","verdict","deny","cause","no-red","ms",1500,"mutants_off",true,"bindings_loads",2,"bindings_ms",3000]`,
		},
		"the lookups of the store were counted": {
			domainevent.StoreLookupsCounted{Lookups: 7, Took: 1500 * time.Millisecond},
			`["store lookups","lookups",7,"ms",1500]`,
		},
		"a checkpoint ended": {
			domainevent.CheckpointEnded{Base: "HEAD", Verdict: "allow", Cause: "green", Took: 1500 * time.Millisecond, MutantsOff: true, BindingsLoads: 2, BindingsTook: 3 * time.Second},
			`["checkpoint","base","HEAD","verdict","allow","cause","green","ms",1500,"mutants_off",true,"bindings_loads",2,"bindings_ms",3000]`,
		},
		"a first pass ran": {
			domainevent.FirstPassRan{Packages: 5, Reached: 3, Fallback: true},
			`["first pass","packages",5,"reached",3,"fallback",true]`,
		},
		"upstream moved under the last green": {
			domainevent.LastGreenUpstreamMoved{Old: "a1", New: "b2", Files: []string{"a.go", "b.go"}},
			`["last green upstream moved","old","a1","new","b2","files",["a.go","b.go"]]`,
		},
		"the failing units ran at the skip base": {
			domainevent.SkipBaseRan{Units: 4, Took: 1500 * time.Millisecond},
			`["skip base run","units",4,"ms",1500]`,
		},
		"a Bash call was judged, on a tree green before": {
			domainevent.BashBracketJudged{Route: "tree", Production: 2, Test: 3, GreenBefore: true, Took: 1500 * time.Millisecond},
			`["bash bracket","route","tree","production",2,"test",3,"green_before",true,"refs_moved",false,"put_back",false,"ms",1500]`,
		},
		"a Bash call that moved refs was judged": {
			domainevent.BashBracketJudged{Route: "tree", RefsMoved: true},
			`["bash bracket","route","tree","production",0,"test",0,"green_before",false,"refs_moved",true,"put_back",false,"ms",0]`,
		},
		"a Bash call was put back": {
			domainevent.BashBracketJudged{Route: "write", PutBack: true},
			`["bash bracket","route","write","production",0,"test",0,"green_before",false,"refs_moved",false,"put_back",true,"ms",0]`,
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
