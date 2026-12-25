package git

import "strings"

// ChangedBetween are the files under root that git's diff of the tree-ishes
// from and to names, relative to root; a rename is both names. False when
// git failed: it does not know one of them, or root is in no repo.
func (Adapter) ChangedBetween(root, from, to string) ([]string, bool) {
	out, err := command(root, "diff", "--name-only", "-z", "--relative", "--no-renames", from, to, "--").Output()
	return strings.FieldsFunc(string(out), func(c rune) bool { return c == 0 }), err == nil
}
