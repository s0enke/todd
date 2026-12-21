package git

import "os/exec"

func AddWorktree(wt string, treeish string, root string) ([]byte, error) {
	add := exec.Command("git", "worktree", "add", "--detach", wt, treeish)
	add.Dir = root
	newVar, newVar1 := add.CombinedOutput()
	return newVar, newVar1
}

func Prefix(root string) []byte {
	rel, _ := exec.Command("git", "-C", root, "rev-parse", "--show-prefix").Output()
	return rel
}

func RemoveWorktree(root string, wt string) {
	_ = exec.Command("git", "-C", root, "worktree", "remove", "--force", wt).Run()
}
