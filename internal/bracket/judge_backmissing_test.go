package bracket

import (
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
	"testing"
)

// A changed path that is gone from disk by the time the call is judged
// is no step back to the last green that holds it (#1493, roborev 1501).
func TestJudgeTreeChecksAChangedFileGoneFromDisk(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green", "x.go": ""}}
	edits := vcs.Call{Before: "t1", After: "t2", Changes: []vcs.Change{{Path: "x.go", Status: vcs.Modified}}}
	check := &treeCheck{cause: "over-implemented", reason: "x.go is gone"}

	got := JudgeTree(git.Adapter{}, edits, last, t.TempDir(), fixture.IsGo, tree(map[string]string{"a_test.go": "green", "x.go": ""}), check.check)

	if cause(got) != "bash-put-back" || len(check.calls) != 1 {
		t.Errorf("JudgeTree = %q after %d tree checks, want the check's put-back: x.go is gone", got, len(check.calls))
	}
}
