package bracket

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// A call that deletes a test file new since the last green, and leaves no
// code file different from it, is back at the last green (#1493).
func TestJudgeTreeKeepsADeletionBackToTheLastGreen(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green"}}
	deletes := vcs.Call{Before: "t1", After: "t2", Changes: []vcs.Change{{Path: "b_test.go", Status: vcs.Deleted}}}
	check := &treeCheck{cause: "test-passes"}

	got := JudgeTree(git.Adapter{}, deletes, last, t.TempDir(), fixture.IsGo, tree(map[string]string{"a_test.go": "green", "b_test.go": "red"}), check.check)

	if got != "" || len(check.calls) != 0 {
		t.Errorf("JudgeTree = %q after %d tree checks, want it kept and none", got, len(check.calls))
	}
}

// Every path the call changed counts, not the last one: a file the last
// green lacks before one it holds still goes back (#1493).
func TestJudgeTreePutsBackAFileTheLastGreenLacksBeforeOneItHolds(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green"}}
	two := vcs.Call{Before: "t1", After: "t2", Changes: []vcs.Change{{Path: "research/x.go", Status: vcs.Modified}, {Path: "a_test.go", Status: vcs.Modified}}}
	check := &treeCheck{}
	root := t.TempDir()
	for path, content := range map[string]string{"research/x.go": "new", "a_test.go": "green"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got := JudgeTree(git.Adapter{}, two, last, root, fixture.IsGo, tree(map[string]string{"research/x.go": "old", "a_test.go": "red"}), check.check)

	if cause(got) != "bash-put-back" {
		t.Errorf("JudgeTree = %q, want a put-back: the last green has no research/x.go", got)
	}
}
