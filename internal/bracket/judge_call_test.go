package bracket

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// writeRoute is a fake Write route: it records the changes it was asked
// to judge and answers reason.
type writeRoute struct {
	reason string
	calls  []vcs.Change
}

func (w *writeRoute) write(ch vcs.Change) string {
	w.calls = append(w.calls, ch)
	return w.reason
}

// A call that adds or changes exactly one code file goes the Write route
// (#1545), on any tree: one that isn't green, and one with no last green
// yet. Its answer is the route's; the tree check stays out.
func TestJudgeCallJudgesOneCodeFileAsAWrite(t *testing.T) {
	red := record{files: map[string]string{"a_test.go": "green"}, changed: []string{"a.go"}}
	for name, last := range map[string]Green{"red": red, "no last green": nil} {
		for _, status := range []vcs.Status{vcs.Modified, vcs.Added} {
			ch := vcs.Change{Path: "a_test.go", Status: status}
			write, check := &writeRoute{reason: "bash-put-back: test-passes"}, &treeCheck{}

			got := JudgeCall(git.Adapter{}, vcs.Call{Before: "t1", After: "t2", Changes: []vcs.Change{ch}}, last, t.TempDir(), fixture.IsGo, greenTree, write.write, check.check)

			if got != "bash-put-back: test-passes" || len(write.calls) != 1 || write.calls[0] != ch || len(check.calls) != 0 {
				t.Errorf("%s, %s: JudgeCall = %q after writes %v and %d tree checks; want the route's answer for %v and no tree check", name, status, got, write.calls, len(check.calls), ch)
			}
		}
	}
}

// A call that moved a ref stays unjudged, also with one code file.
func TestJudgeCallKeepsACallThatMovedARef(t *testing.T) {
	write := &writeRoute{reason: "bash-put-back: red"}
	moved := onGreen
	moved.RefsMoved = true

	if got := JudgeCall(git.Adapter{}, moved, greenLast, t.TempDir(), fixture.IsGo, greenTree, write.write, (&treeCheck{}).check); got != "" || len(write.calls) != 0 {
		t.Errorf("JudgeCall = %q after writes %v, want it kept and none", got, write.calls)
	}
}

// A one-file call back at the last green stays unjudged (#1493): that tree
// was judged green already.
func TestJudgeCallKeepsAWriteBackAtTheLastGreen(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green"}}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a_test.go"), []byte("green"), 0o644); err != nil {
		t.Fatal(err)
	}
	write := &writeRoute{reason: "bash-put-back: red"}

	if got := JudgeCall(git.Adapter{}, onGreen, last, root, fixture.IsGo, tree(map[string]string{"a_test.go": "red"}), write.write, (&treeCheck{}).check); got != "" || len(write.calls) != 0 {
		t.Errorf("JudgeCall = %q after writes %v, want it kept and none", got, write.calls)
	}
}

// Two code files, or a deletion, keep today's rule: JudgeTree, with no
// Write route. Here the tree was green before, so the tree check judges.
func TestJudgeCallJudgesOtherCallsAsATree(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green", "a.go": "green"}}
	before := tree(map[string]string{"a_test.go": "green", "a.go": "green"})
	for name, changes := range map[string][]vcs.Change{
		"two":     {{Path: "a_test.go", Status: vcs.Modified}, {Path: "a.go", Status: vcs.Modified}},
		"deleted": {{Path: "a.go", Status: vcs.Deleted}},
	} {
		write, check := &writeRoute{reason: "bash-put-back: red"}, &treeCheck{cause: "test-weakened", reason: "lost"}

		got := JudgeCall(git.Adapter{}, vcs.Call{Before: "t1", After: "t2", Changes: changes}, last, t.TempDir(), fixture.IsGo, before, write.write, check.check)

		if cause(got) != "bash-put-back" || len(write.calls) != 0 || len(check.calls) != 1 {
			t.Errorf("%s: JudgeCall = %q after writes %v and %d tree checks; want the tree check's put-back and no write", name, got, write.calls, len(check.calls))
		}
	}
}
