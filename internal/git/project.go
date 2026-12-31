package git

import (
	"slices"
	"strings"
)

// Project names the project that root is a copy of: the root commits of
// HEAD, sorted, and root's folder in the repo, as "<id> <id>:<folder>/". ""
// without a commit or a repo.
func (Adapter) Project(root string) string {
	ids := strings.Fields(output(root, "rev-list", "--max-parents=0", "HEAD"))
	if len(ids) == 0 {
		return ""
	}
	slices.Sort(ids)
	return strings.Join(ids, " ") + ":" + strings.TrimSuffix(string(prefix(root)), "\n")
}
