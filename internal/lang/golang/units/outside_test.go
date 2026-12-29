package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// A failed unit tells whether a test of it failed, and what it printed on
// standard error too: go prints a panic there (#2096). A unit that passes
// tells neither, and its data sets are found beside such output, also in the
// middle of a line.
func TestRanTellsAFailureOutsideTheTests(t *testing.T) {
	for name, c := range map[string]struct {
		script  string
		outside bool
		output  []string
		sets    []string
	}{
		"a failed check": {`echo '=== RUN   TestA'; echo '--- FAIL: TestA (0.00s)'; echo FAIL; exit 1`, false,
			[]string{"=== RUN   TestA", "--- FAIL: TestA (0.00s)", "FAIL"}, nil},
		"a failure after the test": {`echo '=== RUN   TestA'; echo '--- PASS: TestA (0.00s)'; echo FAIL; exit 1`, true,
			[]string{"=== RUN   TestA", "--- PASS: TestA (0.00s)", "FAIL"}, nil},
		"an exit in the test": {`echo '=== RUN   TestA'; exit 1`, true,
			[]string{"=== RUN   TestA"}, nil},
		"a panic": {`echo '=== RUN   TestA'; echo 'panic: boom' >&2; exit 2`, true,
			[]string{"=== RUN   TestA", "panic: boom"}, nil},
		"a pass": {`echo '=== RUN   TestA'; printf 'a warning' >&2; printf '\026=== RUN   TestA/x\n'; echo 'another' >&2; ` +
			`printf '\026--- PASS: TestA (0.00s)\n    \026--- PASS: TestA/x (0.00s)\n'`, false,
			nil, []string{"TestA/x"}},
	} {
		t.Run(name, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "a.test")
			if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+c.script+"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			u := &unit{Package: "example.com/a", Test: "TestA", dir: t.TempDir(), binary: bin}

			_ = ran(u, filepath.Join(t.TempDir(), "cov"), "1m", nil) // no counters: reading them fails after the run

			if u.Outside != c.outside || !slices.Equal(u.Output, c.output) || !slices.Equal(u.sets, c.sets) {
				t.Errorf("outside %v, output %q, sets %q; want %v, %q, %q", u.Outside, u.Output, u.sets, c.outside, c.output, c.sets)
			}
		})
	}
}
