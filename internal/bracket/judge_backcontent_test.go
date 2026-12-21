package bracket

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// A path the call changed is back only when it reads as the last green
// does after the call: a .toddignore that the same call widened hides the
// edit from Changed, not from the record (#1493, roborev 1498).
func TestJudgeTreePutsBackAChangeChangedDoesNotList(t *testing.T) {
	last := record{files: map[string]string{"calc.go": "green", "a_test.go": "green"}}
	edits := vcs.Call{Before: "t1", After: "t2", Changes: []vcs.Change{{Path: "calc.go", Status: vcs.Modified}}}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "calc.go"), []byte("hidden"), 0o644); err != nil {
		t.Fatal(err)
	}
	check := &treeCheck{}

	got := JudgeTree(git.Adapter{}, edits, last, root, fixture.IsGo, tree(map[string]string{"calc.go": "red", "a_test.go": "red"}), check.check)

	if cause(got) != "bash-put-back" {
		t.Errorf("JudgeTree = %q, want a put-back: calc.go differs from the last green", got)
	}
}
