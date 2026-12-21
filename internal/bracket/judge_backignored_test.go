package bracket

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// A code file the last green does not hold (one .toddignore hides, which
// Changed leaves out) is no step back to it: a call that changed one goes
// back as before, though nothing listed differs (#1493, roborev 1486).
func TestJudgeTreePutsBackACallToAFileTheLastGreenLacks(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green"}}
	hidden := vcs.Call{Before: "t1", After: "t2", Changes: []vcs.Change{{Path: "research/x.go", Status: vcs.Modified}}}
	check := &treeCheck{}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "research"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "research", "x.go"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := JudgeTree(git.Adapter{}, hidden, last, root, fixture.IsGo, tree(map[string]string{"research/x.go": "old"}), check.check)

	if cause(got) != "bash-put-back" {
		t.Errorf("JudgeTree = %q, want a put-back: the last green has no research/x.go", got)
	}
}
