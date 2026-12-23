package runner

import (
	"os"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs"
)

// CoverageMap runs each test unit alone with coverage in a shadow copy of
// root (with files set) and returns the code each one ran. Any failure is
// one problem: the map is all or nothing; timedOut says the run was killed
// at the test timeout. The map is cached (#145): only the units the
// changes since the cached map may affect run again.
func CoverageMap(vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string) (m lang.CoverageMap, timedOut bool, problem string) {
	shadow, problem := ShadowWith(vcs, root, files, VendorOf(l)...)
	if problem != "" {
		return lang.CoverageMap{}, false, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	m, _, _, timedOut, problem = CoverageRunIn(vcs, l, c, root, shadow, files, nil, false)
	return m, timedOut, problem
}
