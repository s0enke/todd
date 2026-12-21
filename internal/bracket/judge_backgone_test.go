package bracket

import (
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
	"testing"
)

// An empty code file the last green holds is missing after a call that
// deletes it: that call is no step back to the last green (#1493).
func TestJudgeTreePutsBackADeletedEmptyFileTheLastGreenHolds(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green", "x.go": ""}}
	deletes := vcs.Call{Before: "t1", After: "t2", Changes: []vcs.Change{{Path: "x.go", Status: vcs.Deleted}}}
	check := &treeCheck{cause: "over-implemented", reason: "x.go went"}

	got := JudgeTree(git.Adapter{}, deletes, last, t.TempDir(), fixture.IsGo, tree(map[string]string{"a_test.go": "green", "x.go": ""}), check.check)

	if cause(got) != "bash-put-back" || len(check.calls) != 1 {
		t.Errorf("JudgeTree = %q after %d tree checks, want the check's put-back: x.go is gone since the last green", got, len(check.calls))
	}
}
