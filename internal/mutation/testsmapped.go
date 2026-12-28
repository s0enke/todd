package mutation

import (
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/lang"
)

// testsMapped says whether the map's units ran the tests in dirs as they
// are with the edit (#1389, #1391): else they may not be what the tests run
// now, as a test that now starts a program. The map is of the root's tree,
// so only an edit that writes another content to a test file there, or adds
// one, tells them apart. A map of a tree that has the edit differs from the
// root's too: not, though it may be.
func (s Selection) testsMapped(dirs map[string]bool) bool {
	if !dirs[filepath.Dir(s.f.File)] || s.l.Classify(s.f.File) != lang.Test {
		return true
	}
	b, err := os.ReadFile(filepath.Join(s.root, s.f.File))
	return err == nil && string(b) == s.f.Content
}
