package git

import "strings"

// output is git's trimmed output of args in root; "" when git fails: it
// writes nothing to stdout.
func output(root string, args ...string) string {
	out, _ := command(root, args...).Output()
	return strings.TrimSpace(string(out))
}
