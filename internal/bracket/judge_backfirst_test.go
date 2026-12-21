package bracket

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// A call is back only when every path it changed is: one that differs
// from the last green before one that matches it still goes to the check
// (#1493).
func TestJudgeTreeChecksACallWhoseFirstPathDiffers(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green", "calc.go": "green"}}
	edits := vcs.Call{Before: "t1", After: "t2", Changes: []vcs.Change{{Path: "calc.go", Status: vcs.Modified}, {Path: "a_test.go", Status: vcs.Modified}}}
	root := t.TempDir()
	for path, content := range map[string]string{"calc.go": "new", "a_test.go": "green"} {
		if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	check := &treeCheck{cause: "over-implemented", reason: "calc.go is untested"}

	got := JudgeTree(git.Adapter{}, edits, last, root, fixture.IsGo, tree(map[string]string{"a_test.go": "green", "calc.go": "green"}), check.check)

	if cause(got) != "bash-put-back" || len(check.calls) != 1 {
		t.Errorf("JudgeTree = %q after %d tree checks, want the check's put-back: calc.go differs from the last green", got, len(check.calls))
	}
}
