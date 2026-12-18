package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A wrong test row leaves the tree red; a git restore through Bash puts
// the tree back to the last green, so the call stays, silent and
// unchecked: that tree was judged green already (#1493).
func TestBashRestoreToTheLastGreenIsKept(t *testing.T) {
	dir, metrics := bashProject(t)
	bashGreen(t, dir, bashFiles)
	fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), bashFiles["calc_test.toy"]+"test_wrong() {\n\t[ \"$(add 1 1)\" = 3 ]\n}\n")

	out := bashCall(t, dir, "PostToolUse", func() {
		if b, err := exec.Command("git", "-C", dir, "restore", "calc_test.toy").CombinedOutput(); err != nil {
			t.Fatalf("git restore: %v: %s", err, b)
		}
	})

	if out != "" {
		t.Errorf("answer %q, want silence", out)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "calc_test.toy")); string(b) != bashFiles["calc_test.toy"] {
		t.Errorf("calc_test.toy = %q, want the last green's", b)
	}
	if m := bashMetrics(t, metrics); m["put_back"] != false || m["green_before"] != false {
		t.Errorf("metrics %v, want put_back false and green_before false", m)
	}
}
