package logfile

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
)

// The lines whose fields depend on the run: a pass 1 run line has the times
// of the preamble only if one ran, and the reason for it only if there is
// one. A pass 1 progress line has each field that the helper sent, in the
// order of their names (#1879).
func TestEventLineOfAPassOneRun(t *testing.T) {
	for name, c := range map[string]struct {
		event domainevent.Event
		want  string
	}{
		"a run without a preamble": {
			domainevent.PassOneRunPlanned{Package: "calc", Shards: 4, Stored: 3, Whole: true, Path: "helper"},
			`["pass 1 run","package","calc","shards",4,"stored",3,"whole",true,"path","helper"]`,
		},
		"a run with a preamble and its reason": {
			domainevent.PassOneRunPlanned{
				Package: "calc", Shards: 4, Stored: 3, Path: "wrapper",
				Preamble:    &domainevent.PreambleTimes{Took: 3 * time.Second, Timed: 2 * time.Second, Own: time.Second},
				PreambleWhy: "no map",
			},
			`["pass 1 run","package","calc","shards",4,"stored",3,"whole",false,"path","wrapper",` +
				`"preamble ms",3000,"preamble timed ms",2000,"preamble own ms",1000,"preamble why","no map"]`,
		},
		"a run with a preamble that took no time": {
			domainevent.PassOneRunPlanned{Package: "calc", Shards: 1, Path: "wrapper", Preamble: &domainevent.PreambleTimes{}},
			`["pass 1 run","package","calc","shards",1,"stored",0,"whole",false,"path","wrapper",` +
				`"preamble ms",0,"preamble timed ms",0,"preamble own ms",0]`,
		},
		"a run with a reason and no preamble": {
			domainevent.PassOneRunPlanned{Package: "calc", Shards: 1, Stored: 1, Path: "wrapper", PreambleWhy: "no map"},
			`["pass 1 run","package","calc","shards",1,"stored",1,"whole",false,"path","wrapper","preamble why","no map"]`,
		},
		"progress with keys that todd does not know": {
			domainevent.PassOneProgressed{Package: "calc", Fields: map[string]any{"zeta": "z", "event": "start", "new": []int{1, 2}, "mutants": 3}},
			`["pass 1 progress","package","calc","event","start","mutants",3,"new",[1,2],"zeta","z"]`,
		},
		"progress without a field": {
			domainevent.PassOneProgressed{Package: "calc"},
			`["pass 1 progress","package","calc"]`,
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
