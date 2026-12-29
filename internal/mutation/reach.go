package mutation

import (
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// ListReachBy is the reach of each package dir of dirs: the dirs of the
// project's packages its tests reach (lang.TestDepDirser; nil: unknown),
// from one dependency listing of root's tree with file set to content
// (#1390, #1389); nil if l has no such listing. vcs is the port that lists the ignored files.
func ListReachBy(vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, dirs []string) map[string]map[string]bool {
	reach, _ := ListReachBuiltBy(vcs, l, c, root, file, content, dirs)
	return reach
}

// ListReachOfTargets is ListReachBuiltBy for the package dirs of targets,
// with file edited; nil, without a listing, if none of them can have a
// reach's key (reachDirs): the root package never has it, nor does that of
// a test file, whose tests the edit changes (testsMapped). That holds also
// where the map is of the tree after the edit, as for a test refactor
// (#2127). The package of a production file has it: a later edit elsewhere
// finds its answers (#1800).
func ListReachOfTargets(vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, targets map[string]cycle.Target) (reach map[string]map[string]bool, built map[string]bool) {
	dirs := slices.Collect(maps.Keys(targets))
	test := l.Classify(file) == lang.Test
	if !slices.ContainsFunc(dirs, func(d string) bool { return d != "." && (!test || d != filepath.Dir(file)) }) {
		return nil, nil
	}
	return ListReachBuiltBy(vcs, l, c, root, file, content, dirs)
}

// ListReachBuiltBy is ListReachBy with the files a build of the listed
// packages compiles, from the same listing (#1389); built is nil if l
// can't say or the listing doesn't parse: unknown.
func ListReachBuiltBy(vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, dirs []string) (reach map[string]map[string]bool, built map[string]bool) {
	t, ok := l.(lang.TestDepDirser)
	if !ok {
		return nil, nil // no listing: the reach is unknown
	}
	shadow, problem := runner.ShadowWith(vcs, root, map[string]string{file: content}, runner.VendorOf(l)...)
	if problem != "" {
		return nil, nil // no tree with the edit to list: unknown
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	stdout, exit, timedOut, err := c.List(shadow, l.DepsCommand())
	if err != nil || exit != 0 || timedOut {
		return nil, nil // a run that errs has no stdout: unknown
	}
	reach = map[string]map[string]bool{}
	for _, d := range dirs {
		if reach[d], err = t.TestDepDirs(stdout, d); err != nil {
			return nil, nil // a listing that does not parse: unknown
		}
	}
	if b, ok := l.(lang.BuiltFileser); ok {
		if built, err = b.BuiltFiles(stdout); err != nil {
			built = nil
		}
	}
	return reach, built
}
