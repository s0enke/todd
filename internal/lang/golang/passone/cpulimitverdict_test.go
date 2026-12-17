package main

import "testing"

// A run its CPU limit ended is cpulimit (#1047), which run counts as killed
// without a rerun; the wall limit's timeout stays timedout.
func TestVerdictCPULimit(t *testing.T) {
	if got := verdict(outcome{signaled: true, code: -1, cpuLimited: true}); got != "cpulimit" {
		t.Errorf("verdict = %q, want cpulimit", got)
	}
}
