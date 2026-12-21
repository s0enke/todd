package check

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// headTestPackages are the test packages HEAD's map marks, the checkpoint's
// last green (Q104, #1684): none without a map, so production.
func headTestPackages(root string) ([]string, string) {
	head, _ := covcache.LoadHead(root)
	return head.TestPackages, ""
}

// lastGreenTestPackages are the test packages the last green marks for the
// edit check: its map's, else HEAD's (no run); with no map, those of a
// listing of HEAD's tree (Q104, #1684).
func lastGreenTestPackages(vcs vcs.VCS, l lang.Language, t lang.TestPackager, c runner.Config, root string) ([]string, string) {
	if m, ok := base.Map(root); ok {
		return m.TestPackages, ""
	}
	dir, done, problem := baseCopy(vcs, l, root, "HEAD")
	if problem != "" {
		return nil, problem
	}
	defer done()
	return testPackagesIn(l, t, c, dir)
}

// judgedKinds is l with the test packages that both the listing of the
// tree the check judges (root with files set to their content) and the
// last green mark (Q104, #1684): an edit that marks a dir of production
// code meets the production gate until a green saves the mark. lastGreen
// is asked only when the judged tree has a test package. l if it has no
// test packages; a problem if the tree can't be copied, the listing fails
// or the last green's fact is unknown (Q128).
func judgedKinds(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, lastGreen func() ([]string, string)) (lang.Language, string) {
	t, ok := l.(lang.TestPackager)
	if !ok {
		return l, ""
	}
	judged, problem := listedTestPackages(vcs, l, t, c, root, files)
	if len(judged) == 0 { // a problem comes with no dirs
		return l, problem
	}
	marked, problem := lastGreen()
	if problem != "" {
		return l, problem
	}
	var dirs []string
	for _, d := range judged {
		if slices.Contains(marked, d) {
			dirs = append(dirs, d)
		}
	}
	return t.WithTestPackages(dirs), ""
}

// listedTestPackages are the test packages t's listing gives for root with
// files set to their content; a problem if the tree can't be copied or the
// listing fails, times out or does not parse.
func listedTestPackages(vcs vcs.VCS, l lang.Language, t lang.TestPackager, c runner.Config, root string, files map[string]string) ([]string, string) {
	shadow, problem := runner.ShadowWith(vcs, root, files, runner.VendorOf(l)...)
	if problem != "" {
		return nil, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	return testPackagesIn(l, t, c, shadow)
}

// testPackagesIn are the test packages t's listing of the tree in dir
// gives; a problem if the listing fails, times out or does not parse.
func testPackagesIn(l lang.Language, t lang.TestPackager, c runner.Config, dir string) ([]string, string) {
	argv := l.DepsCommand()
	stdout, exit, timedOut, err := c.Run(dir, c.TestTimeout, argv)
	if err == nil && exit == 0 && !timedOut {
		var dirs []string
		if dirs, err = t.ParseTestPackages(stdout); err == nil {
			return dirs, ""
		}
	}
	return nil, fmt.Sprintf("the dependency listing %q failed (exit %d, timed out %v, %v), so a testing helper's kind is unknown (Q104): fix what makes it fail, or go back to the last commit with git restore", strings.Join(argv, " "), exit, timedOut, err)
}
