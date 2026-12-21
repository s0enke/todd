package bracket

import (
	"errors"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// treeCheck is a fake tree check: it records the trees it was asked about
// and answers cause, reason and err.
type treeCheck struct {
	cause, reason string
	err           error
	calls         [][2]string
}

func (f *treeCheck) check(before, after string) (string, string, error) {
	f.calls = append(f.calls, [2]string{before, after})
	return f.cause, f.reason, f.err
}

// A call on a green tree: a_test.go was the last green's before it, and
// nothing else differed. After the call, a_test.go differs from it.
var (
	greenLast = record{files: map[string]string{"a_test.go": "green"}, changed: []string{"a_test.go"}}
	greenTree = tree(map[string]string{"a_test.go": "green"})
	onGreen   = vcs.Call{Before: "t1", After: "t2", Changes: []vcs.Change{{Path: "a_test.go", Status: vcs.Modified}}}
)

// On a green tree, the tree check judges the tree after against the tree
// before; it allows, so the call stays.
func TestJudgeTreeKeepsWhatTheTreeCheckAllows(t *testing.T) {
	check := &treeCheck{}

	got := JudgeTree(git.Adapter{}, onGreen, greenLast, "/p", fixture.IsGo, greenTree, check.check)

	if got != "" {
		t.Errorf("JudgeTree = %q, want it kept", got)
	}
	if len(check.calls) != 1 || check.calls[0] != [2]string{"t1", "t2"} {
		t.Errorf("tree check calls %v, want one of (t1, t2)", check.calls)
	}
}

// What the tree check denies goes back, with the check's cause and reason.
func TestJudgeTreePutsBackWhatTheTreeCheckDenies(t *testing.T) {
	check := &treeCheck{cause: "test-weakened", reason: "a detected mutant is lost"}

	got := JudgeTree(git.Adapter{}, onGreen, greenLast, "/p", fixture.IsGo, greenTree, check.check)

	if cause(got) != "bash-put-back" || !strings.Contains(got, "a_test.go") || !strings.Contains(got, "test-weakened: a detected mutant is lost") {
		t.Errorf("JudgeTree = %q, want a bash-put-back naming a_test.go and the check's reason", got)
	}
}

// A call that leaves the tests red or amber is put back with the bracket's
// own reason: the check's "a checkpoint needs a green tree" would send the
// agent to retry the same command (#1467).
func TestJudgeTreePutsBackATreeLeftFailingWithItsOwnReason(t *testing.T) {
	for _, failing := range []string{"red", "amber/compile-error"} {
		check := &treeCheck{cause: failing, reason: "a checkpoint needs a green tree"}

		got := JudgeTree(git.Adapter{}, onGreen, greenLast, "/p", fixture.IsGo, greenTree, check.check)

		if cause(got) != "bash-put-back" || strings.Contains(got, "checkpoint") || !strings.Contains(got, "Edit/Write") {
			t.Errorf("%s: JudgeTree = %q, want a bash-put-back pointing to Edit/Write", failing, got)
		}
	}
}

// A tree check that fails puts the call back as a todd-error.
func TestJudgeTreePutsBackWhenTheTreeCheckFails(t *testing.T) {
	check := &treeCheck{err: errors.New("worktree")}

	got := JudgeTree(git.Adapter{}, onGreen, greenLast, "/p", fixture.IsGo, greenTree, check.check)

	if cause(got) != "todd-error" || !strings.Contains(got, "worktree") {
		t.Errorf("JudgeTree = %q, want a todd-error naming the failure", got)
	}
}

// A call that changed no code, or moved a ref, stays without a tree check.
func TestJudgeTreeDoesNotCheckACallItKeepsUnjudged(t *testing.T) {
	moved := onGreen
	moved.RefsMoved = true
	for name, c := range map[string]vcs.Call{"no code changes": {Before: "t1", After: "t2"}, "refs moved": moved} {
		check := &treeCheck{cause: "test-weakened"}

		got := JudgeTree(git.Adapter{}, c, greenLast, "/p", fixture.IsGo, greenTree, check.check)

		if got != "" || len(check.calls) != 0 {
			t.Errorf("%s: JudgeTree = %q after %d tree checks, want it kept and none", name, got, len(check.calls))
		}
	}
}

// On a tree that wasn't green, the call goes back without a tree check.
func TestJudgeTreeDoesNotCheckATreeThatIsntGreen(t *testing.T) {
	check := &treeCheck{}

	got := JudgeTree(git.Adapter{}, onGreen, greenLast, "/p", fixture.IsGo, tree(map[string]string{"a_test.go": "red"}), check.check)

	if cause(got) != "bash-put-back" || len(check.calls) != 0 {
		t.Errorf("JudgeTree = %q after %d tree checks, want a put-back and none", got, len(check.calls))
	}
}
