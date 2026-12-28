package cached

import (
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/testrun"
)

// A tree that todd cannot read for the map, and has not run, is asked about
// with no unit: a cause the run gives is the answer, with its problem. If it
// gives none, or the question is no start's, the scan's problem is (#2065).
func TestMapsOfATreeItCannotRead(t *testing.T) {
	unread := testrun.MapA{Problem: "cannot read"}
	none := []string{"/root map[f:set] []"}
	for _, c := range []struct {
		name   string
		unseen bool
		run    testrun.MapA
		asked  []string
		want   testrun.MapA
	}{
		{"it does not build", true, testrun.MapA{Problem: "no map", Cause: "compile-error"}, none, testrun.MapA{Problem: "no map", Cause: "compile-error"}},
		{"killed at its limit", true, testrun.MapA{Problem: "no map", Cause: "timeout", TimedOut: true}, none, testrun.MapA{Problem: "no map", Cause: "timeout", TimedOut: true}},
		{"no run took place", true, testrun.MapA{Problem: "no docker"}, none, unread},
		{"it builds", true, testrun.MapA{}, none, unread},
		{"not a start", false, testrun.MapA{Problem: "no map", Cause: "compile-error"}, nil, unread},
	} {
		t.Run(c.name, func(t *testing.T) {
			run := &cannedRun{a: c.run}
			m := Maps{Inner: run, Scan: func(testrun.MapQ) (Scanned, string) { return Scanned{}, "cannot read" }}

			a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Unseen: c.unseen})

			if !reflect.DeepEqual(a, c.want) {
				t.Errorf("got %+v, want %+v", a, c.want)
			}
			if !slices.Equal(run.asked, c.asked) {
				t.Errorf("ran %q, want %q", run.asked, c.asked)
			}
		})
	}
}
