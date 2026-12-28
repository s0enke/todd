package check

import (
	"sync/atomic"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/vcs"
)

// watched is the port of a checkpoint. It keeps the first error of a list of
// the changes in root, the judged tree, so that no reader that drops the
// error makes an allow of it (#2161). A question about another dir, such as
// the copy of the base, does not count.
type watched struct {
	vcs.VCS
	root  string
	first *atomic.Pointer[error]
}

func watch(v vcs.VCS, root string) watched {
	return watched{v, root, &atomic.Pointer[error]{}}
}

func (w watched) Changed(root, rev string) ([]string, error) {
	names, err := w.VCS.Changed(root, rev)
	w.note(root, err)
	return names, err
}

func (w watched) ChangedIn(root, base, tree, dir string) ([]string, error) {
	names, err := w.VCS.ChangedIn(root, base, tree, dir)
	w.note(root, err)
	return names, err
}

func (w watched) note(root string, err error) {
	if err != nil && root == w.root {
		w.first.CompareAndSwap(nil, &err)
	}
}

// or is v, or the todd-error of the first error. A todd-error that is already
// there is more exact: it stays.
func (w watched) or(v judge.Verdict) judge.Verdict {
	if err := w.first.Load(); err != nil && v.Cause != "todd-error" {
		return unlisted("since the base", *err)
	}
	return v
}

// sure is v, or the todd-error of a checkpoint whose port noted an error. It
// is asked before a step moves the last green or drops the skip base: a step
// that runs again must find them where they were. An edit's check has no such
// port and keeps v.
//
// Two places move the last green and do not ask: gate, and the end of a
// removal (testEdited, base.RemovalEndedRun). A checkpoint reaches them only
// through testsSinceBase, on the copy of the base, whose last green goes with
// the copy.
func sure(port vcs.VCS, v judge.Verdict) judge.Verdict {
	if w, ok := port.(watched); ok {
		return w.or(v)
	}
	return v
}
