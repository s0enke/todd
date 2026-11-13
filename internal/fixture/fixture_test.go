package fixture

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Committed writes each file, in dirs too, and commits them all as HEAD of
// a repo of its own: nothing is left to commit.
func TestCommitted(t *testing.T) {
	dir := Committed(t, map[string]string{"go.mod": "module calc\n", "calc/calc.go": "package calc\n"})

	if b, err := os.ReadFile(filepath.Join(dir, "calc/calc.go")); err != nil || string(b) != "package calc\n" {
		t.Errorf("calc/calc.go: %q, %v", b, err)
	}
	top, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if want, _ := filepath.EvalSymlinks(dir); err != nil || string(top) != want+"\n" {
		t.Errorf("repo top %q (%v), want %s", top, err, want)
	}
	if status, err := exec.Command("git", "-C", dir, "status", "--porcelain").Output(); err != nil || len(status) != 0 {
		t.Errorf("status %q (%v), want all committed", status, err)
	}
}
