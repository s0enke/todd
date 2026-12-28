package vcstest

import (
	"path/filepath"
	"slices"
	"strings"
)

// Project names the project that root is a copy of: the RootIDs, sorted, and
// root's folder below Top, as "<id> <id>:<folder>/". "" without RootIDs or
// with NoRepo.
func (m Memory) Project(root string) string {
	if m.NoRepo || len(m.RootIDs) == 0 {
		return ""
	}
	rel, _ := filepath.Rel(m.Top, root)
	under := ""
	if rel != "." {
		under = filepath.ToSlash(rel) + "/"
	}
	return strings.Join(slices.Sorted(slices.Values(m.RootIDs)), " ") + ":" + under
}
