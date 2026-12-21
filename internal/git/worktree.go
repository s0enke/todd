package git

import "os/exec"

// AddWorktree adds a detached git worktree of treeish at wt, for the repo at
// root, and gives git's output. A treeish the repo does not know is an
// error.
func AddWorktree(wt string, treeish string, root string) ([]byte, error) {
	add := exec.Command("git", "worktree", "add", "--detach", wt, treeish)
	add.Dir = root
	return add.CombinedOutput()
}

// Prefix is root's path in its repo, as git rev-parse --show-prefix gives
// it: slash-separated, with a trailing slash and newline; only the newline
// at the repo's top, and empty without a repo.
func Prefix(root string) []byte {
	rel, _ := exec.Command("git", "-C", root, "rev-parse", "--show-prefix").Output()
	return rel
}

// RemoveWorktree removes the worktree wt from the repo at root, changes and
// all. A failure is not reported.
func RemoveWorktree(root string, wt string) {
	_ = exec.Command("git", "-C", root, "worktree", "remove", "--force", wt).Run()
}
