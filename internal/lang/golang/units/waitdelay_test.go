package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A unit whose test binary ended while a process it started still holds its
// output ends too, as under go test: a cut test may leave such a process
// behind (#1458).
func TestRanEndsWithItsTestBinary(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "a.test")
	script := "#!/bin/sh\necho '=== RUN   TestA'\nsleep 20 &\nexit 2\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	u := &unit{Package: "example.com/a", Test: "TestA", dir: t.TempDir(), binary: bin}

	_ = ran(u, filepath.Join(t.TempDir(), "cov"), "1m", nil)

	if !u.Failed || u.Elapsed >= 15*time.Second {
		t.Errorf("failed %v after %v, want it failed when its binary exits", u.Failed, u.Elapsed)
	}
}
