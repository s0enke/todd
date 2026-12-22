package main

import (
	"reflect"
	"testing"
)

// run hands each mutant's verdict to the runner as soon as it is final
// (#1732), so a run cut off midway keeps the verdicts it found: a type-check
// removal after the check, a kill or a survival as its run ends, before the
// next mutant's run ends. A mutant that timed out in the queue has its
// verdict only from its rerun alone (killed in a rerun alone, none when todd
// reruns it); one that errored has none.
func TestRunVerdicts(t *testing.T) {
	for _, tc := range []struct {
		reruns string
		want   []string
	}{
		{"", []string{"removed d", "killed a", "escaped b", "escaped c"}},
		{"alone", []string{"removed d", "killed a", "escaped b", "killed c"}},
		{"defer", []string{"removed d", "killed a", "escaped b"}},
	} {
		var got, atB []string
		calls := map[string]int{}
		rr := runner{
			baseline: func(string) string { return "" },
			typeCheck: func([]mutant, string) (map[int]bool, string) {
				return map[int]bool{4: true}, ""
			},
			mutant: func(m mutant, _ entry, _ string) string {
				calls[m.ID]++
				switch m.ID {
				case "a":
					return "cpulimit"
				case "b":
					atB = append([]string(nil), got...)
					return "escaped"
				case "c":
					if calls["c"] == 1 {
						return "timedout"
					}
					return "escaped"
				}
				return "errored"
			},
			verdict: func(v string, e entry) { got = append(got, v+" "+string(e)) },
			reruns:  tc.reruns,
		}
		listing := make([]entry, 5)
		for i, id := range []string{"a", "b", "c", "d", "e"} {
			listing[i] = raw(`{"ID":"` + id + `"}`)
		}
		plan := []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}, {N: 3, ID: "c"}, {N: 4, ID: "d"}, {N: 5, ID: "e"}}

		_, problem := run(plan, listing, "calc", 1, rr)

		want := make([]string, len(tc.want))
		for i, w := range tc.want {
			want[i] = w[:len(w)-1] + `{"ID":"` + w[len(w)-1:] + `"}`
		}
		if problem != "" || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(atB, want[:2]) {
			t.Errorf("reruns %q: verdicts %q, at b's run %q (%q); want %q, then the first two", tc.reruns, got, atB, problem, want)
		}
	}
}
