package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// What a unit prints on standard error is output only: a line there that
// looks like an event of a test makes no data set, and a process that the test
// leaves behind with it open holds nothing up (#2096).
func TestStandardErrorOfAUnitIsOutputOnly(t *testing.T) {
	for name, c := range map[string]struct {
		script string
		output []string
	}{
		"an event of a test": {`echo '=== RUN   TestA'; printf '\026=== RUN   TestA/x\n' >&2; exit 1`,
			[]string{"=== RUN   TestA", "\x16=== RUN   TestA/x"}},
		"a process left behind": {`echo '=== RUN   TestA'; sleep 20 >/dev/null & echo '--- PASS: TestA (0.00s)'`,
			nil},
	} {
		t.Run(name, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "a.test")
			if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+c.script+"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			u := &unit{Package: "example.com/a", Test: "TestA", dir: t.TempDir(), binary: bin}

			_ = ran(u, filepath.Join(t.TempDir(), "cov"), "1m", nil) // no counters: reading them fails after the run

			if u.gone || len(u.sets) != 0 || !slices.Equal(u.Output, c.output) || u.Elapsed >= 20*time.Second {
				t.Errorf("gone %v, sets %q, output %q after %v; want the unit, no sets, %q, before 20s", u.gone, u.sets, u.Output, u.Elapsed, c.output)
			}
		})
	}
}
