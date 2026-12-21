package check

import (
	"os"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// classified is l with the test packages of root's tree with file set to
// content (#629), if file's package is one: the map of the last green, else
// HEAD's, marks it, and a listing of that tree confirms it (a production
// package may import it now). Otherwise l, and without a run if the map
// does not mark it. ponytail: a package production in the map that only
// tests build against now stays production until the next green saves it.
func classified(vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) lang.Language {
	t, ok := l.(lang.TestPackager)
	if !ok || l.Classify(file) != lang.Production {
		return l
	}
	if m, ok := base.Map(root); !ok || !slices.Contains(m.TestPackages, filepath.Dir(file)) {
		return l
	}
	shadow, problem := runner.ShadowWith(vcs, root, map[string]string{file: content}, runner.VendorOf(l)...)
	if problem != "" {
		return l
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	stdout, exit, _, _ := c.Run(shadow, c.TestTimeout, l.DepsCommand())
	if exit != 0 {
		return l
	}
	dirs, _ := t.ParseTestPackages(stdout) // a run that fails to start or times out, or a stream that does not parse, has none
	return t.WithTestPackages(dirs)        // file's package not among them: production, as a production package imports it now
}

// judgedTree is l with the test packages of the tree the check judges: root
// with files set to their content (#1684). The listing of that tree gives a
// testing helper's kind, for whichever file the check judges; the stored
// map is no second source. l if it has no test packages; l without test
// packages if the tree can't be copied or the listing fails.
func judgedTree(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string) lang.Language {
	t, ok := l.(lang.TestPackager)
	if !ok {
		return l
	}
	shadow, problem := runner.ShadowWith(vcs, root, files, runner.VendorOf(l)...)
	if problem != "" {
		return l
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	stdout, exit, _, _ := c.Run(shadow, c.TestTimeout, l.DepsCommand())
	if exit != 0 {
		return l
	}
	dirs, _ := t.ParseTestPackages(stdout) // a run that fails to start or times out, or a stream that does not parse, has none
	if len(dirs) == 0 {
		return l // no testing helper: l as it is, with what wraps it
	}
	return t.WithTestPackages(dirs)
}
