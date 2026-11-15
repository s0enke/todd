package runner

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// LogTo's file gets the config's log lines too.
func TestLogTo(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "check.log")

	Config{}.LogTo(path).LogLine("check")

	b, _ := os.ReadFile(path) // no file: no line
	var line struct{ Msg string }
	if err := json.Unmarshal(b, &line); err != nil || line.Msg != "check" {
		t.Errorf("log %q (%v), want the check line", b, err)
	}
}
