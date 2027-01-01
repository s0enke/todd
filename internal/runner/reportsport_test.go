package runner

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/savedby"
	"github.com/s0enke/todd/internal/testrun"
)

// The port for reports as todd wires it: the check of an edit runs for the
// first question about a report, and the next one takes the stored report. A
// checkpoint has no store (#1834): it runs for each question and tells of no
// miss.
func TestReportsTakesAStoredReportInTheCheckOfAnEdit(t *testing.T) {
	key := []string{"mutate", "calc"}
	for name, tc := range map[string]struct {
		edit   bool
		stored []bool // by question
		heard  []domainevent.Event
	}{
		"the check of an edit": {true, []bool{false, true}, []domainevent.Event{
			domainevent.StoreMissOfRun{Store: "report", Argv: key},
			domainevent.StoreHitOfRun{Store: "report", Argv: key, Clone: savedby.Own},
		}},
		"a checkpoint": {false, []bool{false, false}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
			var heard domaineventtest.Memory
			c := LoadConfig()
			c.Cache = t.TempDir()
			c.Events = &heard
			if tc.edit {
				c.Outcomes = &OutcomeCache{Lang: toytest.LookedUp{}, Root: root}
			}
			run := func(testrun.ReportQ) testrun.ReportA { return testrun.ReportA{{Bytes: []byte("report")}} }
			q := testrun.ReportQ{Root: root, Runs: []testrun.MutationRun{testrun.ToolRun{Argv: key}}, Keep: func([]byte) bool { return true }}

			for i, stored := range tc.stored {
				want := testrun.ReportA{{Bytes: []byte("report"), Stored: stored}}
				if got := Reports(git.Adapter{}, c, run).Report(q); !reflect.DeepEqual(got, want) {
					t.Errorf("answer %d: %+v; want %+v", i+1, got, want)
				}
			}

			var got []domainevent.Event // of the store: a run of a tool is an event too
			for _, e := range heard.Events() {
				switch e.(type) {
				case domainevent.StoreMissOfRun, domainevent.StoreHitOfRun:
					got = append(got, e)
				}
			}
			if !reflect.DeepEqual(got, tc.heard) {
				t.Errorf("heard %+v; want %+v", got, tc.heard)
			}
		})
	}
}
