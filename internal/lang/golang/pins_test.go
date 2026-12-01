package golang

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// TestsDiffMutation runs mutago through its config script, on the changed
// lines of dir, with only tests against each mutant, each stopped after
// limit (#496, #654), in todd's wrapper (#754).
func TestTestsDiffMutationArgv(t *testing.T) {
	argv, report := Go{}.TestsDiffMutation("calc", []string{"TestAdd", "TestSub"}, 30*time.Second)

	want := []string{"sh", "-c", mutagoRun, "sh", "--todd-limit=30", "--todd-run=^(TestAdd|TestSub)$", "--git-diff-lines", "--git-diff-base=HEAD", "./calc"}
	if !slices.Equal(argv, want) || report != "report.json" {
		t.Errorf("argv %q, report %q; want %q, report.json", argv, report, want)
	}
}

// Covered skips a block that did not run before it looks at its file
// (#654): a line with no file name before the position is no error then.
func TestCoveredSkipsUnrunBlockFirst(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "calc"), 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := Go{}.Covered(root, "calc", []byte("mode: set\n:3.24,5.2 1 0\n"))

	if err != nil || len(got) != 0 {
		t.Errorf("Covered = %q, %v; want none, no error", got, err)
	}
}
