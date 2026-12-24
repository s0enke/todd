package main

import (
	"reflect"
	"testing"
)

// The queue arms the idle cut (#1918) at the planned wall limit of a run whose
// limit it widened, on each path a mutant runs on. A run with no CPU limit, the
// helper's own rerun and todd's rerun alone are not armed: they end at that
// limit already.
func TestRunArmsTheIdleCut(t *testing.T) {
	type armed struct {
		path          string
		limit, idleAt int64
	}
	for name, tc := range map[string]struct {
		reruns string
		m      mutant
		want   []armed
	}{
		"own build, then the helper's own rerun": {"", mutant{N: 1, ID: "a", LimitMs: 12000, CPULimitMs: 30000}, []armed{{"own", 48000, 12000}, {"own", 12000, 0}}},
		"own build, deferred to todd's rerun":    {"defer", mutant{N: 1, ID: "a", LimitMs: 12000, CPULimitMs: 30000}, []armed{{"own", 48000, 12000}}},
		"switched":                               {"defer", mutant{N: 2, ID: "b", LimitMs: 12000, CPULimitMs: 30000}, []armed{{"switched", 48000, 12000}}},
		"in the copy of the tree":                {"defer", mutant{N: 2, ID: "b", LimitMs: 12000, CPULimitMs: 30000, ChildRuns: []string{"^(TestX)$"}}, []armed{{"child", 48000, 12000}}},
		"todd's rerun alone":                     {"alone", mutant{N: 1, ID: "a", LimitMs: 12000, CPULimitMs: 30000}, []armed{{"own", 12000, 0}}},
		"no CPU limit":                           {"defer", mutant{N: 1, ID: "a", LimitMs: 12000}, []armed{{"own", 12000, 0}}},
	} {
		t.Run(name, func(t *testing.T) {
			var got []armed
			ran := func(path string, m mutant) string {
				got = append(got, armed{path, m.LimitMs, m.idleCutMs})
				return "timedout"
			}
			rr := runner{
				baseline: func(string) string { return "" },
				oneBuildKinds: func([]mutant, string) (map[int]fallbackKind, bool) {
					return map[int]fallbackKind{1: "own"}, false
				},
				tree:     func([]mutant, string) string { return "" },
				mutant:   func(m mutant, _ entry, _ string) string { return ran("own", m) },
				switched: func(m mutant, _ string) string { return ran("switched", m) },
				child:    func(m mutant, _ string) string { return ran("child", m) },
				reruns:   tc.reruns,
			}

			run([]mutant{tc.m}, []entry{raw(`{"ID":"a"}`), raw(`{"ID":"b"}`)}, "calc", 1, rr)

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("runs %v, want %v", got, tc.want)
			}
		})
	}
}
