package main

import (
	"reflect"
	"testing"
)

// The progress line of each mutant names it, with the wall limit it ran
// under and the wall and CPU ms of its test runs (#1499): 4× the planned
// limit in the queue with a CPU limit, the planned one without, and the
// planned one on the line of a rerun alone, with that rerun's own times.
func TestRunProgressUsed(t *testing.T) {
	var lines []map[string]any
	asked := int64(0)
	rr := runner{
		baseline: func(string) string { return "" },
		mutant: func(m mutant, _ entry, _ string) string {
			return map[string]string{"a": "timedout", "b": "killed"}[m.ID]
		},
		split: func() (int64, int64) { return 40, 9 },
		used: func(n int) (int64, int64) {
			asked++
			return int64(n)*1000 + asked, asked
		},
		progress: func(line map[string]any) {
			if line["event"] != "start" {
				lines = append(lines, line)
			}
		},
	}

	_, problem := run([]mutant{{N: 1, ID: "a", LimitMs: 100, CPULimitMs: 5000}, {N: 2, ID: "b", LimitMs: 300}}, []entry{raw(`{"ID":"a"}`), raw(`{"ID":"b"}`)}, "calc", 1, rr)

	want := []map[string]any{
		{"event": "progress", "done": 1, "buildMs": int64(40), "testMs": int64(9), "mutant": "a", "limitMs": int64(400), "wallMs": int64(1001), "cpuMs": int64(1)},
		{"event": "progress", "done": 2, "buildMs": int64(40), "testMs": int64(9), "mutant": "b", "limitMs": int64(300), "wallMs": int64(2002), "cpuMs": int64(2)},
		{"event": "rerun", "done": 1, "buildMs": int64(40), "testMs": int64(9), "mutant": "a", "limitMs": int64(100), "wallMs": int64(1003), "cpuMs": int64(3)},
	}
	if problem != "" || !reflect.DeepEqual(lines, want) {
		t.Errorf("got %v (%q), want %v", lines, problem, want)
	}
}
