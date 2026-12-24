package main

import (
	"reflect"
	"testing"
)

// The progress line of a cut run has idleCut: true (#1918), with the limit it
// ran under; the lines of another mutant and of the rerun alone do not have the
// field. The cut mutant reruns alone, and that rerun gives its verdict.
func TestRunProgressIdleCut(t *testing.T) {
	var lines []map[string]any
	cut := map[int]bool{}
	rr := runner{
		baseline: func(string) string { return "" },
		mutant: func(m mutant, _ entry, _ string) string {
			if m.ID == "a" && m.idleCutMs != 0 {
				cut[m.N] = true
				return "timedout"
			}
			return "escaped"
		},
		split: func() (int64, int64) { return 40, 9 },
		used:  func(int) (int64, int64) { return 100, 2 },
		idleCut: func(n int) bool {
			was := cut[n]
			delete(cut, n)
			return was
		},
		progress: func(line map[string]any) {
			if line["event"] != "start" {
				lines = append(lines, line)
			}
		},
	}

	rep, problem := run([]mutant{{N: 1, ID: "a", LimitMs: 100, CPULimitMs: 5000}, {N: 2, ID: "b", LimitMs: 100, CPULimitMs: 5000}}, []entry{raw(`{"ID":"a"}`), raw(`{"ID":"b"}`)}, "calc", 1, rr)

	want := []map[string]any{
		{"event": "progress", "done": 1, "buildMs": int64(40), "testMs": int64(9), "mutant": "a", "limitMs": int64(400), "wallMs": int64(100), "cpuMs": int64(2), "idleCut": true},
		{"event": "progress", "done": 2, "buildMs": int64(40), "testMs": int64(9), "mutant": "b", "limitMs": int64(400), "wallMs": int64(100), "cpuMs": int64(2)},
		{"event": "rerun", "done": 1, "buildMs": int64(40), "testMs": int64(9), "mutant": "a", "limitMs": int64(100), "wallMs": int64(100), "cpuMs": int64(2)},
	}
	if problem != "" || !reflect.DeepEqual(lines, want) {
		t.Errorf("got %v (%q), want %v", lines, problem, want)
	}
	if rep.Reruns != 1 || len(rep.Escaped) != 2 || len(rep.Killed) != 0 {
		t.Errorf("%d reruns, escaped %s, killed %s; want one rerun and both escaped", rep.Reruns, rep.Escaped, rep.Killed)
	}
}
