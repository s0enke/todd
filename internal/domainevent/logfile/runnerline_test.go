package logfile

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/savedby"
)

// The line of each domain event of the runner: its name and its fields, all
// of them, in their order (#1876).
func TestEventLineOfTheRunner(t *testing.T) {
	for name, c := range map[string]struct {
		event domainevent.Event
		want  string
	}{
		"a tool ran": {
			domainevent.ToolRan{Argv: []string{"go", "test"}, Took: 1500 * time.Millisecond, Exit: 2, TimedOut: true},
			`["tool run","argv",["go","test"],"ms",1500,"exit",2,"timed_out",true]`,
		},
		"the stderr of a tool was kept": {
			domainevent.ToolStderrKept{Argv: []string{"go", "test"}, Stderr: []string{"a", "b"}},
			`["tool stderr","argv",["go","test"],"stderr",["a","b"]]`,
		},
		"a test failed": {
			domainevent.TestFailed{Package: "calc", Test: "TestAdd", Output: "a\nb", Truncated: 3},
			`["failing test","package","calc","test","TestAdd","output","a\nb","truncated",3]`,
		},
		"a package was timed": {
			domainevent.PackageTimed{Package: "calc", ExpectedMs: int64(20), Actual: 1500 * time.Millisecond, Result: "pass", Limit: time.Minute},
			`["package time","package","calc","expected_ms",20,"actual_ms",1500,"result","pass","limit","1m0s"]`,
		},
		"a package without an expected time was timed": {
			domainevent.PackageTimed{Package: "calc", Actual: time.Second, Result: "fail", Limit: time.Minute},
			`["package time","package","calc","expected_ms",null,"actual_ms",1000,"result","fail","limit","1m0s"]`,
		},
		"a stored run of the asking clone was taken": {
			domainevent.StoredRunTaken{Argv: []string{"go", "test"}, Clone: savedby.Own},
			`["stored run","argv",["go","test"],"own_clone",1]`,
		},
		"a stored run was taken, not known whose": {
			domainevent.StoredRunTaken{Argv: []string{"go", "test"}},
			`["stored run","argv",["go","test"]]`,
		},
		"a run took results from the store": {
			domainevent.StoreHits{Store: "package pass", Hits: []savedby.Clone{savedby.Own, savedby.Other, savedby.Other, savedby.Unknown}, Runs: 5},
			`["store hit","store","package pass","hits",4,"runs",5,"own_clone",1,"other_clone",2]`,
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
