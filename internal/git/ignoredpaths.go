package git

import "strings"

// Ignored are the untracked paths under root that git ignores, relative to
// root: a dir ignored as a whole is one entry that ends in "/". None
// without a repo.
func (Adapter) Ignored(root string) []string {
	ignored, _ := command(root, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory").Output()
	return strings.FieldsFunc(string(ignored), func(r rune) bool {
		return r == 0
	})
}
