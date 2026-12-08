package main

import (
	"slices"
	"testing"
	"time"
)

// switchedRun runs one switched mutant against the one-build binary in its dir
// (#1118): it sets TODD_MUTANT so the switches select this mutant, passes the
// mutant's own tests and limit, and reads the run's outcome as a verdict.
func TestSwitchedRun(t *testing.T) {
	var gotDir, gotBin string
	var gotEnv, gotArgs []string
	var gotLimit time.Duration
	run := func(dir string, limit time.Duration, env []string, bin string, args ...string) outcome {
		gotDir, gotLimit, gotEnv, gotBin, gotArgs = dir, limit, env, bin, args
		return outcome{exited: true, code: 1}
	}
	m := mutant{N: 5, Tests: []string{"TestX"}, LimitMs: 2000}

	got := switchedRun("calc", "bin", m, run)

	if got != "killed" {
		t.Errorf("verdict = %q, want killed", got)
	}
	if gotDir != "calc" || gotBin != "bin" {
		t.Errorf("ran dir %q bin %q; want calc, bin", gotDir, gotBin)
	}
	if !slices.Contains(gotEnv, "TODD_MUTANT=5") {
		t.Errorf("env = %v; want TODD_MUTANT=5 set", gotEnv)
	}
	if gotLimit != 2*time.Second {
		t.Errorf("limit = %v; want 2s", gotLimit)
	}
	if !slices.Contains(gotArgs, "-test.run=^(TestX)$") || !slices.Contains(gotArgs, "-test.failfast") {
		t.Errorf("args = %v; want the selection and failfast", gotArgs)
	}
}
