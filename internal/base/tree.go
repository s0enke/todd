package base

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/runner"
)

// Tree copies root to a new shadow copy as it was at since (#1033): each
// file changed since set back, one new since left out, not emptied (an
// empty Go file doesn't build). A changed file a record has no content of
// (one that is no code) stays as on disk (#1589). The caller removes it.
func Tree(root string, since cycle.Base) (string, string) {
	dir, err := runner.ShadowCopy(root)
	back := map[string][]byte{}
	for _, f := range since.Changed(root) {
		if b, ferr := since.File(root, f); ferr == nil {
			back[filepath.FromSlash(f)] = b
		} else if err == nil {
			if !errors.Is(ferr, errNoContent) { // new since; else the last green had it: as on disk
				err = os.Remove(filepath.Join(dir, filepath.FromSlash(f)))
			}
		}
	}
	if err == nil {
		err = runner.WriteFiles(dir, back)
	}
	if err != nil {
		_ = os.RemoveAll(dir)
		return "", "todd could not copy the tree of the last green (" + err.Error() + ")"
	}
	return dir, ""
}
