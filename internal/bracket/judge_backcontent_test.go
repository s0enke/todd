package bracket

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/toddignore"
)

// A path the call changed is back only when it reads as the last green
// does after the call: a .toddignore that the same call widened hides the
// edit from Changed, not from the record (#1493, roborev 1498).
func TestJudgeTreePutsBackAChangeChangedDoesNotList(t *testing.T) {
	last := record{files: map[string]string{"calc.go": "green", "a_test.go": "green"}}
	edits := Call{Before: "t1", After: "t2", Changes: []Change{{Path: "calc.go", Status: Modified}}}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "calc.go"), []byte("hidden"), 0o644); err != nil {
		t.Fatal(err)
	}
	check := &treeCheck{}

	got := JudgeTree(toddignore.VCS, edits, last, root, isGo, tree(map[string]string{"calc.go": "red", "a_test.go": "red"}), check.check)

	if cause(got) != "bash-put-back" {
		t.Errorf("JudgeTree = %q, want a put-back: calc.go differs from the last green", got)
	}
}
