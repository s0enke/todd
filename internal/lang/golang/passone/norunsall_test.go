package main

import (
	"slices"
	"testing"
	"time"
)

// todd plans the -run patterns of every selection (#1148), so a plan entry
// without them runs all the package's tests once: its Tests do not select.
func TestSwitchedRunNoRunsRunsAll(t *testing.T) {
	var ran [][]string
	run := func(_ string, _ time.Duration, _ []string, _ string, args ...string) outcome {
		ran = append(ran, args)
		return outcome{exited: true}
	}

	got := switchedRun("calc", "bin", mutant{N: 1, Tests: []string{"TestX"}, LimitMs: 1000}, run)

	if got != "escaped" || len(ran) != 1 || !slices.Contains(ran[0], "-test.run=") {
		t.Errorf("verdict %q, runs %q; want one escaped run of every test", got, ran)
	}
}
