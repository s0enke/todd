package git

import (
	"os/exec"
	"strings"
)

// Out is git's trimmed output of args in root; "" when git fails: it
// writes nothing to stdout.
func Out(root string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, _ := cmd.Output()
	return strings.TrimSpace(string(out))
}
