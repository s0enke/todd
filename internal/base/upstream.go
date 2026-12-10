package base

import (
	"os/exec"
	"strings"
)

// upstreamBase is git's merge base of root's HEAD with its upstream
// (#1254); "" without a repo, an upstream or a merge base.
func upstreamBase(root string) string {
	mb := exec.Command("git", "merge-base", "HEAD", "@{upstream}")
	mb.Dir = root
	out, _ := mb.Output() // none: git writes nothing to stdout
	return strings.TrimSpace(string(out))
}
