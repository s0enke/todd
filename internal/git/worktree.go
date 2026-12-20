package git

import "os/exec"

func WorktreeAdd(wt string, treeish string, root string) ([]byte, error) {
	add := exec.Command("git", "worktree", "add", "--detach", wt, treeish)
	add.Dir = root
	newVar, newVar1 := add.CombinedOutput()
	return newVar, newVar1
}
