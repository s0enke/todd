package bracket

import (
	"runtime"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// A regular file todd can't read is no step back to the last green, even
// one the record holds empty (#1493, roborev 1504). /proc/self/mem is a
// regular file whose read from the start fails, as root too.
func TestJudgeTreeChecksAFileItCantRead(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("needs /proc/self/mem")
	}
	last := record{files: map[string]string{"a_test.go": "green", "mem": ""}}
	edits := vcs.Call{Before: "t1", After: "t2", Changes: []vcs.Change{{Path: "mem", Status: vcs.Modified}}}
	check := &treeCheck{cause: "over-implemented", reason: "mem is unread"}

	got := JudgeTree(git.Adapter{}, edits, last, "/proc/self", fixture.IsGo, tree(map[string]string{"a_test.go": "green", "mem": ""}), check.check)

	if cause(got) != "bash-put-back" || len(check.calls) != 1 {
		t.Errorf("JudgeTree = %q after %d tree checks, want the check's put-back: mem can't be read", got, len(check.calls))
	}
}
