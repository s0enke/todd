package check

import (
	"errors"
	"io/fs"
	"sync/atomic"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/vcs"
)

// watched is the port of a checkpoint. It keeps the todd-error of the first
// failure of a question about root, the judged tree: a list of the changes
// (#2161), a file at a revision (#2162), a list of the ignored files, or a
// compare of the lock file (#2163). So no reader that drops the error makes an
// allow of it. A question about another dir, such as the copy of the base,
// does not count.
type watched struct {
	vcs.VCS
	root  string
	first *atomic.Pointer[judge.Verdict]
	base  string // the base of the checkpoint, as root's repo names it
}

// watch is v with a wrapper for root, with HEAD as the base. The view of a
// tree that a checkpoint already watches shares its first failure: each of the
// two checkpoints then ends in, and logs, the same verdict.
func watch(v vcs.VCS, root string) watched {
	if view, ok := v.(treeView); ok {
		if project, ok := view.VCS.(watched); ok {
			return watched{v, root, project.first, "HEAD"}
		}
	}
	return watched{v, root, &atomic.Pointer[judge.Verdict]{}, "HEAD"}
}

func (w watched) Changed(root, rev string) ([]string, error) {
	names, err := w.VCS.Changed(root, rev)
	if err != nil {
		w.note(root, unlisted(err))
	}
	return names, err
}

func (w watched) ChangedIn(root, base, tree, dir string) ([]string, error) {
	names, err := w.VCS.ChangedIn(root, base, tree, dir)
	if err != nil {
		w.note(root, unlisted(err))
	}
	return names, err
}

// File has three errors that are answers: rev has no such path, the path is no
// file there, or rev is a commit that the repo lost (one of the record of the
// last green). The base is no such commit: the checkpoint asked Knows for it.
func (w watched) File(root, rev, name string) ([]byte, error) {
	b, err := w.VCS.File(root, rev, name)
	lost := errors.Is(err, vcs.ErrNoCommit) && rev != w.base
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, vcs.ErrNoFile) && !lost {
		w.note(root, judge.Denied("todd-error", "git could not read "+name+" at the base ("+err.Error()+"): run the same step again; if it ends here again, fix what git names"))
	}
	return b, err
}

func (w watched) Ignored(root string) ([]string, error) {
	paths, err := w.VCS.Ignored(root)
	if err != nil {
		w.note(root, judge.Denied("todd-error", "git could not list the ignored files ("+err.Error()+"): run the same step again; if it ends here again, fix what git names"))
	}
	return paths, err
}

func (w watched) Differs(root, rev, name string) (bool, error) {
	differs, err := w.VCS.Differs(root, rev, name)
	if err != nil {
		w.note(root, uncompared(name, err))
	}
	return differs, err
}

// uncompared is the verdict when git failed with err to compare name with its
// version at the base (#2163).
func uncompared(name string, err error) judge.Verdict {
	return judge.Denied("todd-error", "git could not compare "+name+" with its version at the base ("+err.Error()+"): run the same step again; if it ends here again, fix what git names")
}

func (w watched) note(root string, v judge.Verdict) {
	if root == w.root {
		w.first.CompareAndSwap(nil, &v)
	}
}

// or is v, or the todd-error of the first failure. It replaces another
// todd-error too: the failure can be what led to that one.
func (w watched) or(v judge.Verdict) judge.Verdict {
	if first := w.first.Load(); first != nil {
		return *first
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
