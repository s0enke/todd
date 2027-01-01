package cached

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/testrun"
)

// A tree that todd cannot read for the map, and has not run, is asked about
// with no unit: a cause the run gives is the answer, with its problem. If it
// gives none, or the question is no start's, the scan's problem is. The run
// logs one line, with its own problem if it has one (#2065).
func TestMapsOfATreeItCannotRead(t *testing.T) {
	unread := testrun.MapA{Problem: "cannot read"}
	none := []string{"/root map[f:set] []"}
	line := func(timedOut bool, problem string) []string {
		return []string{fmt.Sprintf("coverage map [cached unread units 0 total 0 timed_out %v problem %s]", timedOut, problem)}
	}
	for _, c := range []struct {
		name   string
		unseen bool
		run    testrun.MapA
		asked  []string
		want   testrun.MapA
		lines  []string
	}{
		{"it does not build", true, testrun.MapA{Problem: "no map", Cause: "compile-error"}, none, testrun.MapA{Problem: "no map", Cause: "compile-error"}, line(false, "no map")},
		{"killed at its limit", true, testrun.MapA{Problem: "no map", Cause: "timeout", TimedOut: true}, none, testrun.MapA{Problem: "no map", Cause: "timeout", TimedOut: true}, line(true, "no map")},
		{"no run took place", true, testrun.MapA{Problem: "no docker"}, none, testrun.MapA{Problem: "cannot read; no docker"}, line(false, "no docker")},
		{"killed with no test run", true, testrun.MapA{Problem: "too long", TimedOut: true}, none, testrun.MapA{Problem: "cannot read; too long", TimedOut: true}, line(true, "too long")},
		{"it builds", true, testrun.MapA{}, none, unread, line(false, "cannot read")},
		{"not a start", false, testrun.MapA{Problem: "no map", Cause: "compile-error"}, nil, unread, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			run := &cannedRun{a: c.run}
			var lines []string
			m := Maps{Inner: run, Scan: func(testrun.MapQ) (Scanned, string) { return Scanned{}, "cannot read" }, Log: func(msg string, args ...any) {
				if ms, ok := args[1].(int64); args[0] != "ms" || !ok || ms < 0 || ms > 60_000 {
					t.Errorf("line %v, want its time first", args)
				}
				lines = append(lines, fmt.Sprint(msg, " ", args[2:]))
			}}
			m.Events = lined(m.Log)

			a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Unseen: c.unseen})

			if !reflect.DeepEqual(a, c.want) {
				t.Errorf("got %+v, want %+v", a, c.want)
			}
			if !slices.Equal(run.asked, c.asked) {
				t.Errorf("ran %q, want %q", run.asked, c.asked)
			}
			if !slices.Equal(lines, c.lines) {
				t.Errorf("logged %q, want %q", lines, c.lines)
			}
		})
	}
}
