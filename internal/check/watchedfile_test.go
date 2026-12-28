package check

import (
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/vcs"
)

// unreadable is a port whose reads of a file all end in err.
type unreadable struct {
	vcs.VCS
	err error
}

func (u unreadable) File(_, _, _ string) ([]byte, error) { return []byte("content"), u.err }

// A failed read of a file in the judged tree is the verdict: it names the
// file and git's message (#2162).
func TestWatchedNotesAFailedRead(t *testing.T) {
	w := watch(unreadable{err: errors.New("fatal: a lock")}, "/judged")

	b, err := w.File("/judged", "HEAD", "calc.toy")

	if string(b) != "content" || err == nil {
		t.Errorf("the caller got %q, %v; want the answer of the port", b, err)
	}
	got := sure(w, judge.Allow("green"))
	if got.Verdict != "deny" || got.Cause != "todd-error" {
		t.Errorf("got %+v, want a todd-error", got)
	}
	for _, want := range []string{"calc.toy", "(fatal: a lock)", "run the same step again"} {
		if !strings.Contains(got.Reason, want) {
			t.Errorf("got the reason %q, want %q in it", got.Reason, want)
		}
	}
}

// An answer of the port is no failure, and neither is a failed read in the
// copy of the base, which is in no repository (#2162).
func TestWatchedLeavesOutTheAnswersOfFile(t *testing.T) {
	for name, tc := range map[string]struct {
		root string
		err  error
	}{
		"a file":                  {"/judged", nil},
		"no such path":            {"/judged", fs.ErrNotExist},
		"no file":                 {"/judged", vcs.ErrNoFile},
		"in the copy of the base": {"/copy", errors.New("fatal: no repository")},
	} {
		w := watch(unreadable{err: tc.err}, "/judged")

		_, err := w.File(tc.root, "HEAD", "calc.toy")

		if !errors.Is(err, tc.err) {
			t.Errorf("%s: the caller got %v, want %v", name, err, tc.err)
		}
		if got, want := sure(w, judge.Allow("green")), judge.Allow("green"); got != want {
			t.Errorf("%s: got %+v, want %+v", name, got, want)
		}
	}
}

// The checkpoint of a tree-ish and the one of its dir share the first error:
// the log line of the inner one shows the verdict that the user gets (#2162).
func TestWatchSharesTheFirstErrorOfATreeView(t *testing.T) {
	project := watch(unreadable{err: errors.New("fatal: a lock")}, "/project")
	dir := watch(treeView{VCS: project, root: "/project", dir: "/dir"}, "/dir")
	_, _ = project.File("/project", "HEAD", "calc.toy")

	got := dir.or(judge.Allow("green"))

	if want := project.or(judge.Allow("green")); got != want || got.Cause != "todd-error" {
		t.Errorf("got %+v, want %+v, a todd-error", got, want)
	}
}

// A tree view of a port with no wrapper has a first error of its own.
func TestWatchOfATreeViewWithoutAWrapper(t *testing.T) {
	w := watch(treeView{VCS: unreadable{err: errors.New("fatal: a lock")}, root: "/project", dir: "/dir"}, "/dir")
	_, _ = w.File("/dir", "HEAD", "calc.toy")

	if got := w.or(judge.Allow("green")); got.Cause != "todd-error" {
		t.Errorf("got %+v, want a todd-error", got)
	}
}
