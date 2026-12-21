package bracket

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// A path the snapshots call deleted but that is still on disk (a file new
// since the last green that the same call .gitignores) is no step back to
// the last green (#1493, roborev 1504).
func TestJudgeTreePutsBackADeletionStillOnDisk(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green"}}
	hides := vcs.Call{Before: "t1", After: "t2", Changes: []vcs.Change{{Path: "b_test.go", Status: vcs.Deleted}}}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "b_test.go"), []byte("changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	check := &treeCheck{}

	got := JudgeTree(git.Adapter{}, hides, last, root, fixture.IsGo, tree(map[string]string{"a_test.go": "green", "b_test.go": "red"}), check.check)

	if cause(got) != "bash-put-back" {
		t.Errorf("JudgeTree = %q, want a put-back: b_test.go is still on disk", got)
	}
}
