package git

import (
	"os/exec"
	"strings"
)

func IgnoredPaths(root string) []string {
	ignored, _ := exec.Command("git", "-C", root, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory").Output()
	newVar := strings.FieldsFunc(string(ignored), func(r rune) bool { return r == 0 })
	return newVar
}
