package main

import (
	"fmt"
	"slices"
	"testing"
)

// A mutant's tests that reach it through a child process run in the copy of
// the tree (#1740), after those that only its own process reaches, unless one
// of these detected it. A mutant the one build does not switch, or a copy
// whose tests fail with no mutant, tells nothing of the child: the mutant
// is errored, and todd runs it on its own. A run with no such test makes no
// copy.
func TestRunChild(t *testing.T) {
	own, child := []string{"^(TestIn)$"}, []string{"^(TestChild)$"}
	for _, c := range []struct {
		name        string
		plan        []mutant
		fell        map[int]fallbackKind
		build       bool // the one build failed
		tree        string
		switched    string
		child       []string // its verdicts, one per run
		wantCalls   []string
		wantVerdict string
		wantReruns  int
	}{
		{name: "a child's test detects it", plan: []mutant{{N: 1, ID: "a", ChildRuns: child}}, child: []string{"killed"}, wantCalls: []string{"tree [1]", "child 1"}, wantVerdict: "killed"},
		{name: "a child's test misses it", plan: []mutant{{N: 1, ID: "a", ChildRuns: child}}, child: []string{"escaped"}, wantCalls: []string{"tree [1]", "child 1"}, wantVerdict: "escaped"},
		{name: "an in-process test detects it first", plan: []mutant{{N: 1, ID: "a", Runs: own, ChildRuns: child}}, switched: "killed", wantCalls: []string{"tree [1]", "switched 1"}, wantVerdict: "killed"},
		{name: "an in-process test misses it", plan: []mutant{{N: 1, ID: "a", Runs: own, ChildRuns: child}}, switched: "escaped", child: []string{"killed"}, wantCalls: []string{"tree [1]", "switched 1", "child 1"}, wantVerdict: "killed"},
		{name: "a red copy", plan: []mutant{{N: 1, ID: "a", ChildRuns: child}}, tree: "red", wantCalls: []string{"tree [1]"}, wantVerdict: "errored"},
		{name: "not switched", plan: []mutant{{N: 1, ID: "a", ChildRuns: child}}, fell: map[int]fallbackKind{1: "x"}, wantVerdict: "errored"},
		{name: "a red copy, an in-process test misses it", plan: []mutant{{N: 1, ID: "a", Runs: own, ChildRuns: child}}, tree: "red", switched: "escaped", wantCalls: []string{"tree [1]", "switched 1"}, wantVerdict: "errored"},
		{name: "not switched, an in-process test misses it", plan: []mutant{{N: 1, ID: "a", Runs: own, ChildRuns: child}}, fell: map[int]fallbackKind{1: "x"}, wantCalls: []string{"mutant 1"}, wantVerdict: "errored"},
		{name: "a failed one build", plan: []mutant{{N: 1, ID: "a", ChildRuns: child}}, build: true, wantVerdict: "errored"},
		{name: "a timeout reruns in the copy", plan: []mutant{{N: 1, ID: "a", ChildRuns: child}}, child: []string{"timedout", "escaped"}, wantCalls: []string{"tree [1]", "child 1", "child 1"}, wantVerdict: "escaped", wantReruns: 1},
		{name: "no child", plan: []mutant{{N: 1, ID: "a", Runs: own}}, switched: "escaped", wantCalls: []string{"switched 1"}, wantVerdict: "escaped"},
		{name: "every test, no child", plan: []mutant{{N: 1, ID: "a"}}, switched: "escaped", wantCalls: []string{"switched 1"}, wantVerdict: "escaped"},
		{name: "the copy is of the child's mutants", plan: []mutant{{N: 1, ID: "a", ChildRuns: child}, {N: 2, ID: "b", Runs: own}}, switched: "killed", child: []string{"killed"}, wantCalls: []string{"tree [1]", "child 1", "switched 2"}, wantVerdict: "killed"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var calls []string
			rr := runner{
				baseline: func(string) string { return "" },
				oneBuildKinds: func([]mutant, string) (map[int]fallbackKind, bool) {
					return c.fell, c.build
				},
				mutant: func(m mutant, _ entry, _ string) string {
					calls = append(calls, fmt.Sprint("mutant ", m.N))
					return "escaped"
				},
				switched: func(m mutant, _ string) string {
					calls = append(calls, fmt.Sprint("switched ", m.N))
					return c.switched
				},
				tree: func(plan []mutant, pkg string) string {
					var ns []int
					for _, m := range plan {
						ns = append(ns, m.N)
					}
					calls = append(calls, fmt.Sprint("tree ", ns))
					return c.tree
				},
				child: func(m mutant, _ string) string {
					calls = append(calls, fmt.Sprint("child ", m.N))
					v := c.child[0]
					c.child = c.child[1:]
					return v
				},
			}

			rep, problem := run(c.plan, []entry{raw(`{"ID":"a"}`), raw(`{"ID":"b"}`)}, "calc", 1, rr)

			got := map[string]int{"killed": len(rep.Killed), "escaped": len(rep.Escaped), "errored": len(rep.Errored)}
			if problem != "" || got[c.wantVerdict] != len(c.plan) || rep.Reruns != c.wantReruns {
				t.Errorf("verdicts %v, %d reruns, problem %q; want all %s, %d reruns", got, rep.Reruns, problem, c.wantVerdict, c.wantReruns)
			}
			if !slices.Equal(calls, c.wantCalls) {
				t.Errorf("calls %q; want %q", calls, c.wantCalls)
			}
		})
	}
}
