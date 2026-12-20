// Package git is the Git adapter (#1659): this is the only production code
// that starts git. Each function asks git one question about the project at
// root and gives its answer; Out, which runs any args, is an interim export
// (#1671). Known gap: until the later steps of #1659 (#1664) move their
// calls here, base, bracket, check, cycle and the PHP adapter still start
// git themselves.
package git

import (
	"os/exec"
	"strings"
)

// IgnoredBy are the files under root that the exclude file excludeFrom
// matches, as git ls-files matches them (.gitignore syntax), tracked and
// untracked, by slash path relative to root. Without git: none.
func IgnoredBy(root, excludeFrom string) map[string]bool {
	out, _ := exec.Command("git", "-C", root, "ls-files", "-z", "-c", "-o", "-i", "--exclude-from="+excludeFrom).Output() // none or no git: no output
	set := map[string]bool{}
	for _, p := range strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }) {
		set[p] = true
	}
	return set
}
