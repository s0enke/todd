package check

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// gated is what the gate judges of files (path -> content), the production
// changed since the last green, and the base it judges them against (#2201,
// Q158). A file that the project's tests cannot run once file is set to
// content is left out. One that they could not run at the last green, and now
// can, is all new: the base has no such file. An edit of a file brings it into
// the build only when it changes the file outside its functions, so only such
// a file asks for the listing of the last green. A file that joins by the edit
// of another file is not seen (#2244). A problem if a tree can't be copied or
// its listing fails (Q104).
func gated(vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, since cycle.Base, files map[string]string) (map[string]string, cycle.Base, string) {
	dir, problem := runner.ShadowWith(vcs, root, map[string]string{file: content}, runner.VendorOf(l)...)
	if problem != "" {
		return nil, nil, problem
	}
	defer func() { _ = os.RemoveAll(dir) }()
	now, problem := packagesIn(l, c, dir, slices.Sorted(maps.Keys(files)))
	can := map[string]string{}
	var outside []string // changed outside their functions
	for f := range now {
		can[f] = files[f]
		if head, err := since.File(vcs, root, f); err == nil {
			was, _ := l.Shape(head) // one that does not parse has no whole skeleton
			is, _ := l.Shape([]byte(files[f]))
			if was.Skeleton != is.Skeleton || was.Imports != is.Imports {
				outside = append(outside, f)
			}
		}
	}
	if len(outside) == 0 {
		return can, since, problem
	}
	green, problem := base.Tree(vcs, root, since)
	if problem != "" {
		return nil, nil, problem
	}
	defer func() { _ = os.RemoveAll(green) }()
	then, problem := packagesIn(l, c, green, outside)
	joined := map[string]bool{}
	for _, f := range outside {
		name, could := then[f]
		joined[f] = !could || name == "" && now[f] != ""
	}
	return can, withoutJoined{since, joined}, problem
}

// withoutJoined is a base without the files that joined the build since.
type withoutJoined struct {
	cycle.Base
	joined map[string]bool
}

// File is the base's, or fs.ErrNotExist for a file that joined.
func (b withoutJoined) File(v vcs.VCS, root, file string) ([]byte, error) {
	if b.joined[file] {
		return nil, fs.ErrNotExist
	}
	return b.Base.File(v, root, file)
}

// packagesIn are those of files that the tests of the tree in dir can run,
// each with its package (PackagesOf); a problem if the listing fails, times
// out or does not parse.
func packagesIn(l lang.Language, c runner.Config, dir string, files []string) (map[string]string, string) {
	argv := l.DepsCommand()
	stdout, exit, timedOut, err := c.List(dir, argv)
	if err == nil && exit == 0 && !timedOut {
		var names map[string]string
		if names, err = l.PackagesOf(stdout, files); err == nil {
			return names, ""
		}
	}
	return nil, fmt.Sprintf("the dependency listing %s failed (exit %d, timed out %v, %v), so the files that the tests can run are unknown (Q104): fix what makes it fail, or go back to the last commit with git restore", strings.Join(argv, " "), exit, timedOut, err)
}
