package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// On a green tree, a Bash change the tree check denies goes back with the
// check's cause (#1469): a test that drops its assertion loses the
// mutants it detected, test-weakened.
func TestBashChangeTheTreeCheckDeniesIsPutBack(t *testing.T) {
	dir, metrics := bashProject(t)
	bashGreen(t, dir, bashFiles)

	out := bashCall(t, dir, "PostToolUse", func() {
		fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), ". ./calc.toy\ntest_add() {\n\t:\n}\n")
		fixture.WriteFile(t, filepath.Join(dir, "notes_test.toy"), ". ./calc.toy\n")
	})

	var got bashPostAnswer
	decode(t, out, &got)
	if got.Decision != "block" || !strings.HasPrefix(got.Reason, "bash-put-back: ") || !strings.Contains(got.Reason, "test-weakened") {
		t.Errorf("answer %q, want a bash-put-back block naming test-weakened", out)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "calc_test.toy")); string(b) != bashFiles["calc_test.toy"] {
		t.Errorf("calc_test.toy = %q, want it put back", b)
	}
	if m := bashMetrics(t, metrics); m["green_before"] != true || m["put_back"] != true {
		t.Errorf("metrics %v, want green_before and put_back", m)
	}
}
