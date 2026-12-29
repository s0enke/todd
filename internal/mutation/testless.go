package mutation

import (
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// testless says whether package dir pkg provably has no test that a run of it
// can run (#2130). Three conditions must hold: the tree of the run has a map
// without a unit of pkg, that tree has no test file in pkg, and the language
// runs only the tests of the package itself. If the dir cannot be read, it is
// false. A test file counts by its name, also if a build constraint leaves it
// out.
func (s Selection) testless(pkg string) bool {
	if _, crosses := s.l.(lang.CrossTester); crosses || s.noMap != "" {
		return false
	}
	runs := runsIn(s.cov, pkg, s.l)
	for _, u := range s.cov.Units {
		if runs(u.Package) {
			return false
		}
	}
	entries, err := os.ReadDir(filepath.Join(s.root, pkg))
	if err != nil {
		return false
	}
	for _, e := range entries {
		f := filepath.Join(pkg, e.Name())
		if s.l.Classify(f) == lang.Test && s.files[f] != runner.Removed {
			return false
		}
	}
	for f, content := range s.files {
		if filepath.Dir(f) == pkg && s.l.Classify(f) == lang.Test && content != runner.Removed {
			return false
		}
	}
	return true
}
