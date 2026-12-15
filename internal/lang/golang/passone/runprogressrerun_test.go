package main

import (
	"reflect"
	"testing"
)

// A mutant that timed out in the queue and reruns alone reports a rerun
// line too (#1344): a run cut off during the reruns shows their time.
func TestRunProgressReruns(t *testing.T) {
	var reruns []map[string]any
	rr := runner{
		baseline: func(string) string { return "" },
		mutant:   func(mutant, entry, string) string { return "timedout" },
		split:    func() (int64, int64) { return 40, 9 },
		progress: func(line map[string]any) {
			if line["event"] == "rerun" {
				reruns = append(reruns, line)
			}
		},
	}

	_, problem := run([]mutant{{N: 1, ID: "a"}}, []entry{raw(`{"ID":"a"}`)}, "calc", 1, rr)

	want := []map[string]any{{"event": "rerun", "done": 1, "buildMs": int64(40), "testMs": int64(9)}}
	if problem != "" || !reflect.DeepEqual(reruns, want) {
		t.Errorf("got %v (%q), want %v", reruns, problem, want)
	}
}
