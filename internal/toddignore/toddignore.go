// Package toddignore lists the files a project's .toddignore names (Q78):
// todd leaves them out of the shadow copy, the outcome key, the coverage
// map and the base's change lists and record (#1082).
package toddignore

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Listed are the files under root that root's .toddignore lists, as git
// matches them (.gitignore syntax), tracked and untracked, by slash path
// relative to root. Without .toddignore or git: none.
func Listed(root string) map[string]bool {
	content, _ := os.ReadFile(filepath.Join(root, ".toddignore")) // none: no patterns
	return Lists(root, string(content))
}

// Lists are the files under root that .toddignore would list if it held
// content (#1085): git matches content's patterns, one per line, tracked and
// untracked. It lets an edit's new .toddignore be checked before it lands. An
// empty pattern (a blank line) matches nothing; with no pattern at all git
// lists nothing.
func Lists(root, content string) map[string]bool {
	args := []string{"-C", root, "ls-files", "-z", "-c", "-o", "-i"}
	for _, line := range strings.Split(content, "\n") {
		args = append(args, "--exclude="+line)
	}
	out, _ := exec.Command("git", args...).Output() // none or no git: no output
	listed := map[string]bool{}
	for _, p := range strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }) {
		listed[p] = true
	}
	return listed
}
