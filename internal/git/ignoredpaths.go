package git

import "strings"

// Ignored are the untracked paths under root that git ignores, relative to
// root: a dir ignored as a whole is one entry that ends in "/". An error with
// git's message when git fails, as without a repo.
func (Adapter) Ignored(root string) ([]string, error) {
	ignored, err := run(command(root, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory"))
	return strings.FieldsFunc(string(ignored), func(r rune) bool { return r == 0 }), err
}
