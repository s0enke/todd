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
	return listed(root, filepath.Join(root, ".toddignore"))
}

// Lists are the files under root that .toddignore would list if it held
// content (#1085), so an edit's new .toddignore can be checked before it
// lands. It writes content to a temp file and matches with that, as Listed
// does with the real file, so the two read .gitignore syntax the same way (a
// trailing space trimmed, a # comment, a blank line). No temp file: none.
func Lists(root, content string) map[string]bool {
	f, err := os.CreateTemp("", "toddignore-")
	if err != nil {
		return nil
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, _ = f.WriteString(content)
	return listed(root, f.Name())
}

// listed runs git ls-files with excludeFrom as the exclude file: the real
// .toddignore for Listed, a temp file holding a hypothetical content for Lists.
func listed(root, excludeFrom string) map[string]bool {
	out, _ := exec.Command("git", "-C", root, "ls-files", "-z", "-c", "-o", "-i", "--exclude-from="+excludeFrom).Output() // none or no git: no output
	set := map[string]bool{}
	for _, p := range strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }) {
		set[p] = true
	}
	return set
}
