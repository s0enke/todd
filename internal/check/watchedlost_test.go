package check

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/vcs"
)

// losing is a port that has no commit.
type losing struct{ vcs.VCS }

func (losing) File(_, _, _ string) ([]byte, error) { return nil, vcs.ErrNoCommit }

// A commit of the last green's record can be gone: the reader has another way.
// The base of the checkpoint cannot, as the checkpoint asked for it first
// (#2162).
func TestWatchedNotesALostCommitOnlyAtTheBase(t *testing.T) {
	const id = "1111111111111111111111111111111111111111"
	for _, tc := range []struct{ base, rev, cause string }{
		{"HEAD", "HEAD", "todd-error"},
		{"HEAD", id, "green"},
		{"main", "main", "todd-error"},
		{"main", id, "green"},
	} {
		w := watch(losing{}, "/judged")
		if w.base != "HEAD" {
			t.Errorf("the base is %q, want HEAD, a checkpoint's own", w.base)
		}
		w.base = tc.base

		_, err := w.File("/judged", tc.rev, "a.txt")

		if !errors.Is(err, vcs.ErrNoCommit) {
			t.Errorf("base %s, File at %s: the caller got %v, want vcs.ErrNoCommit", tc.base, tc.rev, err)
		}
		if got := sure(w, judge.Allow("green")); got.Cause != tc.cause {
			t.Errorf("base %s, File at %s: got %+v, want %s", tc.base, tc.rev, got, tc.cause)
		}
	}
}
