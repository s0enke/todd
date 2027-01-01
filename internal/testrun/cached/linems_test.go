package cached

import (
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// slowRun is a run that takes 20 ms and answers with a.
type slowRun struct{ a testrun.MapA }

func (r slowRun) Units(string, map[string]string, []lang.Unit) testrun.MapA {
	time.Sleep(20 * time.Millisecond)
	return r.a
}

// The coverage map line says how long the question took (#532), of a full
// run, of a run of the stale units and of a run with a problem. The clock is
// the bubble's.
func TestMapsLineSaysHowLongTheQuestionTook(t *testing.T) {
	units := []lang.Unit{ran("TestAdd", 1)}
	fine := testrun.MapA{Map: lang.CoverageMap{Units: units, Packages: packages}, Ran: units}
	kept := []covermap.Taken{{Tree: was, Map: wasMap}}
	for _, c := range []struct {
		name string
		kept []covermap.Taken
		a    testrun.MapA
		want string
	}{
		{"full", nil, fine, "coverage map [ms 20 cached full units 1 total 1 timed_out false]"},
		{"stale", kept, fine, "coverage map [ms 20 cached stale units 1 total 4 timed_out false by_test 1]"},
		{"a problem", kept, testrun.MapA{Problem: "no map"}, "coverage map [ms 20 cached stale units 0 total 0 timed_out false problem no map by_test 1]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var lines []string
				m, _ := asking(calc(1, "sub", "add2", "old"), slowRun{c.a}, &mapList{kept: c.kept})
				m.Log = func(msg string, args ...any) {
					if msg == "coverage map" {
						lines = append(lines, fmt.Sprint(msg, " ", args))
					}
				}
				m.Events = lined(m.Log)

				m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}})

				if !slices.Equal(lines, []string{c.want}) {
					t.Errorf("logged %q, want %q once", lines, c.want)
				}
			})
		})
	}
}
