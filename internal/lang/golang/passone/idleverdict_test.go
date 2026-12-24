package main

import "testing"

// A run the idle cut ended is timed out (#1918), whatever its process state
// says: the mark wins over an exit code, a pass, a signal and the CPU limit,
// so todd's own cut never counts as a kill.
func TestVerdictIdleCut(t *testing.T) {
	for _, o := range []outcome{
		{idleCut: true, exited: true, code: 1},
		{idleCut: true, exited: true, code: 0},
		{idleCut: true, signaled: true, code: -1},
		{idleCut: true, signaled: true, code: -1, cpuLimited: true},
	} {
		if got := verdict(o); got != "timedout" {
			t.Errorf("verdict(%+v) = %q, want timedout", o, got)
		}
	}
}
