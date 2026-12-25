package git

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Worktree checks rev out into a new detached git worktree of the repo that
// holds root: the dir of root in it, and remove, which takes the worktree
// out of the repo and off the disk. The error is git's message, trimmed.
func (Adapter) Worktree(root, rev string) (dir string, remove func(), err error) {
	wt, _ := os.MkdirTemp("", "todd-base-") // none: git cannot add the worktree at ""
	if out, err := AddWorktree(wt, rev, root); err != nil {
		_ = os.RemoveAll(wt)
		return "", nil, errors.New(strings.TrimSpace(string(out)))
	}
	rel := Prefix(root) // the worktree add ran: git knows root
	return filepath.Join(wt, strings.TrimSpace(string(rel))), func() {
		RemoveWorktree(root, wt)
		_ = os.RemoveAll(wt)
	}, nil
}

// AddWorktree adds a detached git worktree of treeish at wt, for the repo at
// root, and gives git's output. A treeish the repo does not know is an
// error.
func AddWorktree(wt string, treeish string, root string) ([]byte, error) {
	return command(root, "worktree", "add", "--detach", wt, treeish).CombinedOutput()
}

// Prefix is root's path in its repo, as git rev-parse --show-prefix gives
// it: slash-separated, with a trailing slash and newline; only the newline
// at the repo's top, and empty without a repo.
func Prefix(root string) []byte {
	rel, _ := command(root, "rev-parse", "--show-prefix").Output()
	return rel
}

// RemoveWorktree removes the worktree wt from the repo at root, changes and
// all. A failure is not reported.
func RemoveWorktree(root string, wt string) {
	_ = command(root, "worktree", "remove", "--force", wt).Run()
}
