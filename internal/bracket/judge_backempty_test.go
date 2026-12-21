package bracket

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// An empty code file the last green lacks is there, not missing: a call
// that adds one is no step back to the last green (#1493).
func TestJudgeTreePutsBackAnEmptyFileTheLastGreenLacks(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green"}}
	adds := vcs.Call{Before: "t1", After: "t2", Changes: []vcs.Change{{Path: "x.go", Status: vcs.Added}}}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "x.go"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	check := &treeCheck{cause: "over-implemented", reason: "x.go is untested"}

	got := JudgeTree(git.Adapter{}, adds, last, root, fixture.IsGo, tree(map[string]string{"a_test.go": "green"}), check.check)

	if cause(got) != "bash-put-back" || len(check.calls) != 1 {
		t.Errorf("JudgeTree = %q after %d tree checks, want the check's put-back: x.go is new since the last green", got, len(check.calls))
	}
}
