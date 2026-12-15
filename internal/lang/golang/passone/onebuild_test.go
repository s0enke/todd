package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// switchedRun runs one switched mutant against the one-build binary in its dir
// (#1118): it sets TODD_MUTANT so the switches select this mutant, passes the
// mutant's own -run patterns and limit, and reads the run's outcome as a
// verdict.
func TestSwitchedRun(t *testing.T) {
	var gotDir, gotBin string
	var gotEnv, gotArgs []string
	var gotLimit time.Duration
	run := func(dir string, limit time.Duration, env []string, bin string, args ...string) outcome {
		gotDir, gotLimit, gotEnv, gotBin, gotArgs = dir, limit, env, bin, args
		return outcome{exited: true, code: 1}
	}
	m := mutant{N: 5, Tests: []string{"TestX"}, Runs: []string{"^(TestX)$"}, LimitMs: 2000}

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

// A mutant whose plan carries todd's -run patterns (#1148) runs once per
// pattern, as todd's units run of the same tests does: the first run that does
// not pass decides it. A mutant planned against TestA/x and TestB/y is not
// killed by TestA/y, which a single cross-level pattern would also run.
func TestSwitchedRunPatterns(t *testing.T) {
	a, b := "^(TestA)$/^(x)$", "^(TestB)$/^(y)$"
	for _, tc := range []struct {
		name     string
		outcomes map[string]outcome // by pattern; any other passes
		want     string
		ran      []string
	}{
		{"none fails", map[string]outcome{"^(TestA)$/^(y)$": {exited: true, code: 1}}, "escaped", []string{a, b}},
		{"the second fails", map[string]outcome{b: {exited: true, code: 1}}, "killed", []string{a, b}},
		{"the first fails", map[string]outcome{a: {exited: true, code: 1}}, "killed", []string{a}},
		{"the first times out", map[string]outcome{a: {timedOut: true}}, "timedout", []string{a}},
	} {
		var ran []string
		run := func(_ string, _ time.Duration, _ []string, _ string, args ...string) outcome {
			p := strings.TrimPrefix(args[0], "-test.run=")
			ran = append(ran, p)
			if o, ok := tc.outcomes[p]; ok {
				return o
			}
			return outcome{exited: true}
		}

		got := switchedRun("calc", "bin", mutant{N: 1, Tests: []string{"TestA/x", "TestB/y"}, Runs: []string{a, b}, LimitMs: 1000}, run)

		if got != tc.want || !slices.Equal(ran, tc.ran) {
			t.Errorf("%s: verdict %q after runs %q; want %q after %q", tc.name, got, ran, tc.want, tc.ran)
		}
	}
}

// packageName reads the package clause of a source file; junk that does not
// parse yields the empty string rather than a panic.
func TestPackageName(t *testing.T) {
	if got := packageName([]byte("package calc\n\nfunc F() {}\n")); got != "calc" {
		t.Errorf("packageName = %q, want calc", got)
	}
	if got := packageName([]byte("not go source")); got != "" {
		t.Errorf("packageName of junk = %q, want empty", got)
	}
}
