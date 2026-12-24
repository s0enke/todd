package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// A failed unit's output holds its stderr too, as go test's does: a test cut
// at its timeout prints its goroutines there, which say where it hangs
// (#1458).
func TestRanKeepsAFailedUnitsStderr(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "a.test")
	script := "#!/bin/sh\necho '=== RUN   TestA'\necho 'panic: test timed out after 1s' >&2\necho 'FAIL'\nexit 2\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	u := &unit{Package: "example.com/a", Test: "TestA", dir: t.TempDir(), binary: bin}

	_ = ran(u, filepath.Join(t.TempDir(), "cov"), "1m", nil) // no counters: reading them fails after the run

	if want := []string{"=== RUN   TestA", "panic: test timed out after 1s", "FAIL"}; !slices.Equal(u.Output, want) {
		t.Errorf("output %q, want %q", u.Output, want)
	}
}
