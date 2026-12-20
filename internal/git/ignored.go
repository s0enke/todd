// Package toddignore lists the files a project's .toddignore names (Q78):
// todd leaves them out of the shadow copy, the outcome key, the coverage
// map and the base's change lists and record (#1082).
package git

import (
	"os/exec"
	"strings"
)

// IgnoredBy runs git ls-files with excludeFrom as the exclude file: the real
// .toddignore for Listed, a temp file holding a hypothetical content for Lists.
func IgnoredBy(root, excludeFrom string) map[string]bool {
	out, _ := exec.Command("git", "-C", root, "ls-files", "-z", "-c", "-o", "-i", "--exclude-from="+excludeFrom).Output() // none or no git: no output
	set := map[string]bool{}
	for _, p := range strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }) {
		set[p] = true
	}
	return set
}
