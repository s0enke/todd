package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// shown are the object dirs that the git commands of a repo read as
// alternates (#1571), by the repo's common git dir: a Store's objects while
// WithBase runs. A command's own env carries them, never the process's, so
// git in another repo of the process does not see them. This state replaces
// the process environment; it goes when the git calls are behind a port
// value (#1613).
var shown = struct {
	sync.Mutex
	objects map[string][]string
}{objects: map[string][]string{}}

// showObjects makes objects alternates of each command in the repo of root,
// and of its worktrees, until done. Two shows of one repo at once each last
// until their own done.
func showObjects(root, objects string) (done func()) {
	repo := commonDir(root)
	shown.Lock()
	defer shown.Unlock()
	shown.objects[repo] = append(shown.objects[repo], objects)
	return func() {
		shown.Lock()
		defer shown.Unlock()
		list := shown.objects[repo]
		i := slices.Index(list, objects)
		list = slices.Delete(slices.Clone(list), i, i+1)
		if len(list) == 0 {
			delete(shown.objects, repo)
			return
		}
		shown.objects[repo] = list
	}
}

// command is git with args in dir, with the objects shown for dir's repo as
// its alternates. With none shown, it asks git nothing more.
func command(dir string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	shown.Lock()
	none := len(shown.objects) == 0
	shown.Unlock()
	if none {
		return cmd
	}
	repo := commonDir(dir)
	shown.Lock()
	defer shown.Unlock()
	if objects, ok := shown.objects[repo]; ok {
		cmd.Env = append(os.Environ(), "GIT_ALTERNATE_OBJECT_DIRECTORIES="+strings.Join(objects, string(filepath.ListSeparator)))
	}
	return cmd
}

// commonDir is the absolute common git dir of the repo at dir, the same
// for its worktrees; "" outside a repo.
func commonDir(dir string) string {
	out, _ := exec.Command("git", "-C", dir, "rev-parse", "--path-format=absolute", "--git-common-dir").Output()
	return strings.TrimSpace(string(out))
}
