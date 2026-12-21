package bracket

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// A code file a call turned into a symlink is no step back to the last
// green, even when the link reads as the record holds the file: only a
// regular file is read, so a dangling link or one to a FIFO is never
// followed (#1493, roborev 1501).
func TestJudgeTreeChecksACallThatLinksAFile(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green", "x.go": "green"}}
	links := vcs.Call{Before: "t1", After: "t2", Changes: []vcs.Change{{Path: "x.go", Status: vcs.Modified}}}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "y.txt"), []byte("green"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("y.txt", filepath.Join(root, "x.go")); err != nil {
		t.Fatal(err)
	}
	check := &treeCheck{cause: "over-implemented", reason: "x.go is a link"}

	got := JudgeTree(git.Adapter{}, links, last, root, fixture.IsGo, tree(map[string]string{"a_test.go": "green", "x.go": "green"}), check.check)

	if cause(got) != "bash-put-back" || len(check.calls) != 1 {
		t.Errorf("JudgeTree = %q after %d tree checks, want the check's put-back: x.go is a link now", got, len(check.calls))
	}
}
