package base

import (
	"path/filepath"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/runner"
)

// Tree copies root to a new shadow copy as it was at since (#1033). The
// caller removes it.
func Tree(root string, since cycle.Base) (string, string) {
	files := map[string]string{}
	for _, f := range since.Changed(root) {
		b, _ := since.File(root, f)
		files[filepath.FromSlash(f)] = string(b)
	}
	return runner.ShadowWith(root, files)
}
