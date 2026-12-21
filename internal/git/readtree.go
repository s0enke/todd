package git

import (
	"os/exec"
	"strings"
)

func ReadTree(root string, tree string, dir string) ([]byte, error) {
	id, _ := exec.Command("git", "-C", root, "rev-parse", "--verify", tree+"^{tree}").Output()
	newVar, newVar1 := exec.Command("git", "-C", dir, "read-tree", "-u", "--reset", strings.TrimSpace(string(id))).CombinedOutput()
	return newVar, newVar1
}
