package git

import (
	"os/exec"
	"strings"
)

func ReadTree(dir string, id []byte) ([]byte, error) {
	newVar, newVar1 := exec.Command("git", "-C", dir, "read-tree", "-u", "--reset", strings.TrimSpace(string(id))).CombinedOutput()
	return newVar, newVar1
}
