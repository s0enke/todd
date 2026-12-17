package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// cpuOf reads a passing run's CPU time (user + sys) from the kernel (#1047):
// a run that burns some CPU reads above zero; a failing run and one past its
// wall limit give no measure.
func TestCPUOf(t *testing.T) {
	dir := t.TempDir()
	if ms, ok := cpuOf(dir, time.Minute, "dd", "if=/dev/zero", "of=/dev/null", "bs=1048576", "count=20000"); !ok || ms <= 0 {
		t.Errorf("busy run: got %d ms, ok %v; want above zero, ok", ms, ok)
	}
	if err := os.WriteFile(filepath.Join(dir, "here"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := cpuOf(dir, time.Minute, "sh", "-c", "test -f here"); !ok {
		t.Error("run in dir: got no measure, want ok (a relative path resolves in dir)")
	}
	if _, ok := cpuOf(dir, time.Minute, "sh", "-c", "exit 1"); ok {
		t.Error("failing run: got ok, want no measure")
	}
	if _, ok := cpuOf(dir, 100*time.Millisecond, "sleep", "5"); ok {
		t.Error("run past its wall limit: got ok, want no measure")
	}
}
