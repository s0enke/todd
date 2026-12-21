package base

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/vcs"
)

// Touched are the files a check of root with files set touches (#561):
// those changed since b, those files sets, and each file a unit of m ran
// that is not the version m ran, as when m is HEAD's map and b is T0.
func Touched(vcs vcs.VCS, root string, b cycle.Base, m covermap.Cache, files map[string]string) map[string]bool {
	touched := map[string]bool{}
	for _, f := range b.ChangedBy(vcs, root) {
		touched[f] = true
	}
	for f := range files {
		touched[filepath.ToSlash(f)] = true
	}
	ran := map[string]bool{}
	for _, u := range m.Map.Units {
		for _, bl := range u.Ran {
			ran[bl.File] = true
		}
	}
	for f := range ran {
		now, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(f))) // gone: changed since b
		sum := sha256.Sum256(now)
		if m.Tree.Files[f] != hex.EncodeToString(sum[:]) {
			touched[f] = true
		}
	}
	return touched
}
