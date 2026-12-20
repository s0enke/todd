package git

import "os/exec"

func Ignored(root string) []byte {
	ignored, _ := exec.Command("git", "-C", root, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory").Output()
	return ignored
}

func WorktreeRemove(root string, wt string) {
	_ = exec.Command("git", "-C", root, "worktree", "remove", "--force", wt).Run()
}

func Prefix(root string) []byte {
	rel, _ := exec.Command("git", "-C", root, "rev-parse", "--show-prefix").Output()
	return rel
}

func TreeID(root string, tree string) []byte {
	id, _ := exec.Command("git", "-C", root, "rev-parse", "--verify", tree+"^{tree}").Output()
	return id
}
