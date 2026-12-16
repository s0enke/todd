package mutation

import (
	"os"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// ListReach is the reach of each package dir of dirs: the dirs of the
// project's packages its tests link, from one dependency listing of root's
// tree with file set to content (#1390, #1389); nil if l has no such
// listing.
func ListReach(l lang.Language, c runner.Config, root, file, content string, dirs []string) map[string]map[string]bool {
	t, ok := l.(lang.TestDepDirser)
	if !ok {
		return nil // no listing: the reach is unknown
	}
	shadow, problem := runner.ShadowWith(root, map[string]string{file: content}, runner.VendorOf(l)...)
	if problem != "" {
		return nil // no tree with the edit to list: unknown
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	stdout, exit, timedOut, err := c.Run(shadow, c.TestTimeout, l.DepsCommand())
	if err != nil || exit != 0 || timedOut {
		return nil // a run that errs has no stdout: unknown
	}
	reach := map[string]map[string]bool{}
	for _, d := range dirs {
		if reach[d], err = t.TestDepDirs(stdout, d); err != nil {
			return nil // a listing that does not parse: unknown
		}
	}
	return reach
}
