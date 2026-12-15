package main

import (
	"reflect"
	"sync"
	"testing"
)

// run reports its progress as it goes (#1344): the mutant count at start,
// the one build's switched and own-build counts and whether it failed, then
// after each mutant the count done with the runner's build and test ms so
// far, so a run cut off midway still shows where its time went.
func TestRunProgress(t *testing.T) {
	var mu sync.Mutex
	var lines []map[string]any
	rr := runner{
		baseline: func(string) string { return "" },
		oneBuildOutput: func([]mutant, string) (map[int]fallbackKind, string) {
			return map[int]fallbackKind{2: "unswitchable"}, ""
		},
		switched: func(mutant, string) string { return "killed" },
		mutant:   func(mutant, entry, string) string { return "escaped" },
		split:    func() (int64, int64) { return 40, 9 },
		progress: func(line map[string]any) {
			mu.Lock()
			defer mu.Unlock()
			if ms, ok := line["ms"].(int64); ok && ms >= 0 {
				line["ms"] = "timed" // the one build's wall time
			}
			lines = append(lines, line)
		},
	}

	_, problem := run([]mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}}, []entry{raw(`{"ID":"a"}`), raw(`{"ID":"b"}`)}, "calc", 1, rr)

	want := []map[string]any{
		{"event": "start", "mutants": 2},
		{"event": "build", "switched": 1, "own": 1, "failed": false, "ms": "timed"},
		{"event": "progress", "done": 1, "buildMs": int64(40), "testMs": int64(9)},
		{"event": "progress", "done": 2, "buildMs": int64(40), "testMs": int64(9)},
	}
	if problem != "" || !reflect.DeepEqual(lines, want) {
		t.Errorf("got %v (%q), want %v", lines, problem, want)
	}
}
