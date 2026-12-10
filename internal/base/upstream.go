package base

import (
	"os/exec"
	"strings"
)

// upstreamBase is git's merge base of root's HEAD with its upstream
// (#1254); "" without a repo, an upstream or a merge base.
func upstreamBase(root string) string {
	return gitOut(root, "merge-base", "HEAD", "@{upstream}")
}

// UpstreamMoved is the upstream base now, and the files upstream delivered
// when it moved from r's (#1254): those git changed between the two bases
// whose content on disk is the new base's blob, by git's object ids, named
// from root as the record's are. One gone from both counts too, and a
// rename is both names. None without a repo, an upstream or r's base.
func (r Record) UpstreamMoved(root string) (string, []string) {
	now := upstreamBase(root)
	var files []string
	for _, name := range strings.FieldsFunc(gitOut(root, "diff", "--no-renames", "--relative", "--name-only", "-z", r.Base, now), func(c rune) bool { return c == 0 }) {
		if gitOut(root, "rev-parse", "-q", "--verify", now+":./"+name) == gitOut(root, "hash-object", "--", name) {
			files = append(files, name)
		}
	}
	return now, files
}

// gitOut is git's trimmed output of args in root; "" when git fails: it
// writes nothing to stdout.
func gitOut(root string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, _ := cmd.Output()
	return strings.TrimSpace(string(out))
}
