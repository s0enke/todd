package git

import "strings"

// Out is git's trimmed output of args in root; "" when git fails: it
// writes nothing to stdout.
func Out(root string, args ...string) string {
	out, _ := command(root, args...).Output()
	return strings.TrimSpace(string(out))
}

// UpstreamBase is git's merge base of root's HEAD with its upstream
// (#1254); "" without a repo, an upstream or a merge base.
func UpstreamBase(root string) string {
	return Out(root, "merge-base", "HEAD", "@{upstream}")
}
