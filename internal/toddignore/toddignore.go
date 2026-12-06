// Package toddignore lists the files a project's .toddignore names (Q78):
// todd leaves them out of the shadow copy, the outcome key, the coverage
// map and the base's change lists and record (#1082).
package toddignore

import (
	"os/exec"
	"strings"
)

// Listed are the files under root that root's .toddignore lists, as git
// matches them (.gitignore syntax), tracked and untracked, by slash path
// relative to root. Without .toddignore or git: none.
func Listed(root string) map[string]bool {
	out, _ := exec.Command("git", "-C", root, "ls-files", "-z", "-c", "-o", "-i", "--exclude-from=.toddignore").Output() // none or no git: no output
	listed := map[string]bool{}
	for _, p := range strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }) {
		listed[p] = true
	}
	return listed
}
