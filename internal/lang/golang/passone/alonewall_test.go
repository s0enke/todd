package main

import (
	"reflect"
	"testing"
)

// The 4× wall limit is for the load of the runs beside it (#1741): only a
// run in the queue gets it. A rerun alone, todd's ("alone") or the helper's
// own after its queue, runs at the planned wall limit. The CPU limit stays.
func TestRunAloneKeepsThePlannedWallLimit(t *testing.T) {
	for name, tc := range map[string]struct {
		reruns string
		want   []int64 // the wall limit of each run, in order
	}{
		"the queue, then the helper's own rerun": {"", []int64{48000, 12000}},
		"the queue, deferred to todd's rerun":    {"defer", []int64{48000}},
		"todd's rerun alone":                     {"alone", []int64{12000}},
	} {
		t.Run(name, func(t *testing.T) {
			var walls []int64
			rr := runner{
				baseline: func(string) string { return "" },
				mutant: func(m mutant, _ entry, _ string) string {
					walls = append(walls, m.LimitMs)
					if m.CPULimitMs != 30000 {
						t.Errorf("CPU limit %d ms, want the planned 30000", m.CPULimitMs)
					}
					return "timedout"
				},
				reruns: tc.reruns,
			}

			run([]mutant{{N: 1, ID: "a", LimitMs: 12000, CPULimitMs: 30000}}, []entry{raw(`{"ID":"a"}`)}, "calc", 1, rr)

			if !reflect.DeepEqual(walls, tc.want) {
				t.Errorf("wall limits %v ms, want %v", walls, tc.want)
			}
		})
	}
}
