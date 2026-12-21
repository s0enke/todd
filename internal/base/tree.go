package base

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// Tree copies root to a new shadow copy as it was at since (#1033): each
// file changed since set back, one new since left out, not emptied (an
// empty Go file doesn't build). A changed file a record has no content of
// (one that is no code, the same at the record's Head, above 1 MiB or not
// valid UTF-8) is set back from git when its hash is the record's, else
// stays as on disk (LastGreenFile, #1589, #1624). A file whose content
// atHead kept and that root reaches through a link now is not set back,
// and git is not asked (Record.File): the link stays, and its target is
// set back or left out on its own (roborev 2122). The caller removes it.
func Tree(vcs vcs.VCS, root string, since cycle.Base) (string, string) {
	dir, _, problem := TreeKept(vcs, root, since)
	return dir, problem
}

// TreeKept is Tree with the changed files the copy does not set back:
// those the last green had but neither the record nor git holds the
// content of, and those whose content atHead kept and that root reaches
// through a link now, where the copy gives what the link's target holds
// (LastGreenFile, #1589, #1624). Other content is still written through a
// link until #1534 (Record.File).
func TreeKept(vcs vcs.VCS, root string, since cycle.Base) (string, []string, string) {
	dir, err := runner.ShadowCopy(vcs, root)
	back := map[string][]byte{}
	var kept []string
	for _, f := range since.ChangedBy(vcs, root) {
		if b, ferr := LastGreenFile(root, since, f); ferr == nil {
			back[filepath.FromSlash(f)] = b
		} else if err == nil {
			if !errors.Is(ferr, ErrNoContent) { // new since; else the last green had it: as on disk
				err = os.Remove(filepath.Join(dir, filepath.FromSlash(f)))
			} else {
				kept = append(kept, f)
			}
		}
	}
	if err == nil {
		err = runner.WriteFiles(dir, back)
	}
	if err != nil {
		_ = os.RemoveAll(dir)
		return "", nil, "todd could not copy the tree of the last green (" + err.Error() + ")"
	}
	return dir, kept, ""
}
