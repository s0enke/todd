// Package git is the Git adapter (#1659): this is the only production code
// that asks git about the project's repository. It exports its two adapter
// types, Adapter and Store, and no function: the core asks through the VCS
// port (#1671).
package git

import "strings"

// ignoredBy are the files under root that the exclude file excludeFrom
// matches, as git ls-files matches them (.gitignore syntax), tracked and
// untracked, by slash path relative to root. Without git: none.
func ignoredBy(root, excludeFrom string) map[string]bool {
	out, _ := command(root, "ls-files", "-z", "-c", "-o", "-i", "--exclude-from="+excludeFrom).Output() // none or no git: no output
	set := map[string]bool{}
	for _, p := range strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }) {
		set[p] = true
	}
	return set
}
