package check

import (
	"errors"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/vcs"
)

// tellsWith is a port that names one ignored file and says that a file
// differs, each with err.
type tellsWith struct {
	vcs.VCS
	err error
}

func (p tellsWith) Ignored(string) ([]string, error) { return []string{"env"}, p.err }

func (p tellsWith) Differs(_, _, _ string) (bool, error) { return true, p.err }

// A failed list of the ignored files, or a failed compare of a file, in the
// judged tree is the verdict: it holds git's message and the way out. An
// answer is no failure, and neither is a failure in the copy of the base
// (#2163).
func TestWatchedNotesTheIgnoredFilesAndTheCompare(t *testing.T) {
	const wayOut = " (fatal: a lock): run the same step again; if it ends here again, fix what git names"
	lock := errors.New("fatal: a lock")
	for question, c := range map[string]struct {
		ask    func(w watched, root string) (bool, error) // whether the caller got the answer of the port
		reason string
	}{
		"Ignored": {func(w watched, root string) (bool, error) {
			got, err := w.Ignored(root)
			return slices.Equal(got, []string{"env"}), err
		}, "git could not list the ignored files" + wayOut},
		"Differs": {func(w watched, root string) (bool, error) {
			return w.Differs(root, "HEAD", "deps.lock")
		}, "git could not compare deps.lock with its version at the base" + wayOut},
	} {
		for _, at := range []struct {
			root string
			err  error
			want judge.Verdict
		}{
			{"/judged", lock, judge.Denied("todd-error", c.reason)},
			{"/judged", nil, judge.Allow("green")},
			{"/copy", lock, judge.Allow("green")},
		} {
			w := watch(tellsWith{err: at.err}, "/judged")

			if answer, err := c.ask(w, at.root); !answer || !errors.Is(err, at.err) {
				t.Errorf("%s in %s: the caller got %v, %v; want the answer of the port and %v", question, at.root, answer, err, at.err)
			}
			if got := sure(w, judge.Allow("green")); got != at.want {
				t.Errorf("%s in %s with the error %v: got %+v, want %+v", question, at.root, at.err, got, at.want)
			}
		}
	}
}
