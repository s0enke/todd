package vcstest

import (
	"path/filepath"
	"slices"
	"strings"
)

// Project names the project that root is a copy of: the RootIDs, sorted, and
// root's folder below Top, as "<id> <id>:<folder>/". "" without RootIDs,
// with NoRepo or for a root outside Top.
func (m Memory) Project(root string) string {
	if m.NoRepo || len(m.RootIDs) == 0 {
		return ""
	}
	rel, err := filepath.Rel(m.Top, root)
	if err != nil || !filepath.IsLocal(rel) {
		return ""
	}
	under := ""
	if rel != "." {
		under = filepath.ToSlash(rel) + "/"
	}
	return strings.Join(slices.Sorted(slices.Values(m.RootIDs)), " ") + ":" + under
}
