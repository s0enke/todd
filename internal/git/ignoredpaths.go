package git

import (
	"os/exec"
	"strings"
)

// IgnoredPaths are the untracked paths git ignores under root, relative to
// root: a directory ignored as a whole is one entry ending in "/", an
// ignored file in a directory that is not is its own entry. Without git or
// a repo: none.
func IgnoredPaths(root string) []string {
	ignored, _ := exec.Command("git", "-C", root, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory").Output()
	return strings.FieldsFunc(string(ignored), func(r rune) bool { return r == 0 })
}
