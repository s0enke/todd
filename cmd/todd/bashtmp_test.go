package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A Bash write whose check can't make its temp dir goes back as a todd-error:
// the call has run, so a panic would leave its change unjudged on disk.
func TestBashWriteWithoutATempDirIsPutBack(t *testing.T) {
	dir, _ := bashProject(t)
	bashGreen(t, dir, bashFiles)

	out := bashCall(t, dir, "PostToolUse", func() {
		fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), bashFiles["calc_test.toy"]+"test_sub() {\n\t[ \"$(add 5 -3)\" = 3 ]\n}\n")
		t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	})

	var got bashPostAnswer
	decode(t, out, &got)
	if got.Decision != "block" || !strings.HasPrefix(got.Reason, "todd-error: calc_test.toy put back: ") {
		t.Errorf("answer %q, want a todd-error block naming calc_test.toy", out)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "calc_test.toy")); string(b) != bashFiles["calc_test.toy"] {
		t.Errorf("calc_test.toy = %q, want it put back", b)
	}
}
