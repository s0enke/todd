package base

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/cycle"
)

// Touched are the files a check of root with files set touches (#561):
// those changed since b, those files sets, and each file a unit of m ran
// that is not the version m ran, as when m is HEAD's map and b is T0.
func Touched(root string, b cycle.Base, m covcache.Cache, files map[string]string) map[string]bool {
	touched := map[string]bool{}
	for _, f := range b.Changed(root) {
		touched[f] = true
	}
	for f := range files {
		touched[filepath.ToSlash(f)] = true
	}
	for _, u := range m.Map.Units {
		for _, bl := range u.Ran {
			now, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(bl.File))) // gone: changed since b
			sum := sha256.Sum256(now)
			if m.Tree.Files[bl.File] != hex.EncodeToString(sum[:]) {
				touched[bl.File] = true
			}
		}
	}
	return touched
}
