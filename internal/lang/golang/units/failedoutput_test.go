package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// A unit that fails keeps what it printed (#802); one that passes keeps
// nothing.
func TestRanKeepsAFailedUnitsOutput(t *testing.T) {
	for name, c := range map[string]struct {
		exit string
		want []string
	}{
		"fails":  {"1", []string{"=== RUN   TestA", "    a_test.go:3: want 1", "--- FAIL: TestA (0.00s)"}},
		"passes": {"0", nil},
	} {
		t.Run(name, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "a.test")
			script := "#!/bin/sh\necho '=== RUN   TestA'\necho '    a_test.go:3: want 1'\necho '--- FAIL: TestA (0.00s)'\nexit " + c.exit + "\n"
			if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			u := &unit{Package: "example.com/a", Test: "TestA", dir: t.TempDir(), binary: bin}

			_ = ran(u, filepath.Join(t.TempDir(), "cov"), "1m", nil) // no counters: reading them fails after the run

			if !slices.Equal(u.Output, c.want) {
				t.Errorf("output %q, want %q", u.Output, c.want)
			}
		})
	}
}
