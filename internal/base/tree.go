package base

import (
	"errors"
	"os"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// Tree copies root to a new shadow copy as it was at since (#1033): each
// file changed since set back, one new since left out, not emptied (an
// empty Go file doesn't build). A changed file a record has no content of
// (one that is no code, the same at the record's Head, above 1 MiB or not
// valid UTF-8) is set back from git when its hash is the record's, else
// stays as on disk (LastGreenFile, #1589, #1624). A file that is a link now
// is set back as a regular file, and one under a link that stays in the
// copy is a problem (runner.SetFiles, #1534). The caller removes it.
func Tree(vcs vcs.VCS, root string, since cycle.Base) (string, string) {
	dir, _, problem := TreeKept(vcs, root, since)
	return dir, problem
}

// TreeKept is Tree with the changed files the copy does not set back:
// those the last green had but neither the record nor git holds the
// content of (LastGreenFile, #1589, #1624).
func TreeKept(vcs vcs.VCS, root string, since cycle.Base) (string, []string, string) {
	dir, err := runner.ShadowCopy(vcs, root)
	back := map[string]string{}
	var kept []string
	for _, f := range since.ChangedBy(vcs, root) {
		b, ferr := LastGreenFile(vcs, root, since, f)
		switch {
		case ferr == nil:
			back[f] = string(b)
		case errors.Is(ferr, ErrNoContent): // the last green had it: as on disk
			kept = append(kept, f)
		case Unread(f, ferr) != "":
			_ = os.RemoveAll(dir)
			return "", nil, Unread(f, ferr)
		default: // new since
			back[f] = runner.Removed
		}
	}
	if err == nil {
		err = runner.SetFiles(dir, back, 0o644)
	}
	if err != nil {
		_ = os.RemoveAll(dir)
		return "", nil, "todd could not copy the tree of the last green (" + err.Error() + ")"
	}
	return dir, kept, ""
}
