package check

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
)

// A tree check's verdict, as the bracket takes it (#1469, moved for
// #1545): an allow keeps the call, a deny gives its cause and reason, a
// todd-error is an error.
func TestTreeVerdictForTheBracket(t *testing.T) {
	for _, tc := range []struct {
		v                   judge.Verdict
		cause, reason, fail string
	}{
		{v: judge.Allow("code-unchanged")},
		{v: judge.Denied("test-weakened", "a mutant is lost"), cause: "test-weakened", reason: "a mutant is lost"},
		{v: judge.Denied("red", "a checkpoint needs a green tree"), cause: "red", reason: "a checkpoint needs a green tree"},
		{v: judge.Denied("todd-error", "no worktree"), fail: "no worktree"},
	} {
		cause, reason, err := treeVerdict(tc.v)

		fail := ""
		if err != nil {
			fail = err.Error()
		}
		if cause != tc.cause || reason != tc.reason || fail != tc.fail {
			t.Errorf("treeVerdict(%+v) = %q, %q, %q; want %q, %q, %q", tc.v, cause, reason, fail, tc.cause, tc.reason, tc.fail)
		}
	}
}
