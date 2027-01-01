package logfile

import (
	"encoding/json"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
)

// The line of a miss names the run as the line of its hit does (#1596).
func TestEventLineOfAStoreMiss(t *testing.T) {
	for name, c := range map[string]struct {
		event domainevent.Event
		want  string
	}{
		"the store had no report of a run": {
			domainevent.StoreMissOfRun{Store: "report", Argv: []string{"mutate", "calc"}},
			`["store miss","store","report","argv",["mutate","calc"]]`,
		},
		"the store had no report of a package": {
			domainevent.StoreMissOfPackage{Store: "pass one caught", Package: "calc"},
			`["store miss","store","pass one caught","package","calc"]`,
		},
		"the store had nothing for a question of several runs": {
			domainevent.StoreMissOfTests{Store: "package pass", Runs: 3},
			`["store miss","store","package pass","runs",3]`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			msg, args := EventLine(c.event)
			got, err := json.Marshal(append([]any{msg}, args...))
			if err != nil || string(got) != c.want {
				t.Errorf("line %s, error %v; want %s", got, err, c.want)
			}
		})
	}
}
