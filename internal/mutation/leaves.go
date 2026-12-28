package mutation

import (
	"path/filepath"

	"github.com/s0enke/todd/internal/lang"
)

// leaves says whether the file path is no input of an answer whose tests
// reach dirs, unless one of them read it (#1389, #1391). Code leaves if it
// is of built, the files a build compiles, and outside dirs. A file that is
// neither production nor test code leaves if no build can take it in: a
// package can embed what is below its dir, and a build reads what is in the
// project's root and l's manifest anywhere. A vendored file never leaves,
// and none does if built is nil: unknown.
func leaves(l lang.Language, built, dirs map[string]bool, path string) bool {
	if vendored(l, path) {
		return false
	}
	if built[path] {
		return !dirs[filepath.Dir(path)]
	}
	if built == nil || l.Classify(path) != lang.Other || filepath.Dir(path) == "." || filepath.Base(path) == l.Manifest() {
		return false
	}
	for d := range dirs {
		if rel, _ := filepath.Rel(d, path); filepath.IsLocal(rel) {
			return false
		}
	}
	return true
}
