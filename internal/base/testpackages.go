package base

import (
	"fmt"
	"os"
	"strings"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// TestPackagesIn are the test packages t's listing of the tree in dir
// gives; a problem if the listing fails, times out or does not parse.
func TestPackagesIn(l lang.Language, t lang.TestPackager, c runner.Config, dir string) ([]string, string) {
	argv := l.DepsCommand()
	stdout, exit, timedOut, err := c.List(dir, argv)
	if err == nil && exit == 0 && !timedOut {
		var dirs []string
		if dirs, err = t.ParseTestPackages(stdout); err == nil {
			return dirs, ""
		}
	}
	return nil, fmt.Sprintf("the dependency listing %q failed (exit %d, timed out %v, %v), so a testing helper's kind is unknown (Q104): fix what makes it fail, or go back to the last commit with git restore", strings.Join(argv, " "), exit, timedOut, err)
}

// LastGreenTestPackages are the test packages the base of an edit check
// marks (Q104, #1684): those of the last green's own map file if its
// listing ran (deps not nil) in the check's environment (#1833), else those
// of one listing of the base's tree (Of: the record, else T0). HEAD's map
// is no source. A problem if the tree can't be copied or the listing fails.
func LastGreenTestPackages(vcs vcs.VCS, l lang.Language, t lang.TestPackager, c runner.Config, root string) ([]string, string) {
	if m, ok := covcache.Read[covermap.Taken](root, mapFile); ok && m.Deps != nil && m.Tree.Environment == runner.MapEnvironment(l, c, root) { // deps nil: its listing failed (deps)
		return m.TestPackages, ""
	}
	dir, problem := Tree(vcs, root, Of(vcs, l, root))
	if problem != "" {
		return nil, problem
	}
	defer func() { _ = os.RemoveAll(dir) }()
	return TestPackagesIn(l, t, c, dir)
}
