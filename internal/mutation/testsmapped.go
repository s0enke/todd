package mutation

import (
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/lang"
)

// testsMapped is false if the edit changes the content of a test file in
// dirs, or adds one (#1389, #1391): the package then keeps the key of the
// whole tree. It compares the file on disk with the edit, and does not ask of
// which tree the map is. So it is false too where the map is of the tree with
// the edit (#2127) and shows what the changed test ran.
func (s Selection) testsMapped(dirs map[string]bool) bool {
	if !dirs[filepath.Dir(s.f.File)] || s.l.Classify(s.f.File) != lang.Test {
		return true
	}
	b, err := os.ReadFile(filepath.Join(s.root, s.f.File))
	return err == nil && string(b) == s.f.Content
}
