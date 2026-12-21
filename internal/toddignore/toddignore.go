// Package toddignore lists the files a project's .toddignore names (Q78):
// todd leaves them out of the shadow copy, the outcome key, the coverage
// map and the base's change lists and record (#1082).
package toddignore

import (
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// VCS answers toddignore's question. Interim (#1666): the callers pass the
// port in its place in a later step, and then it goes.
var VCS vcs.VCS = git.Adapter{}

// Listed are the files under root that root's .toddignore lists, as git
// matches them (.gitignore syntax), tracked and untracked, by slash path
// relative to root. Without .toddignore or git: none.
func Listed(vcs vcs.VCS, root string) map[string]bool {
	content, _ := os.ReadFile(filepath.Join(root, ".toddignore")) // none: no patterns
	return vcs.IgnoredBy(root, string(content))
}

// Lists are the files under root that .toddignore would list if it held
// content (#1085), so an edit's new .toddignore can be checked before it
// lands. It asks the same question as Listed, so the two read .gitignore
// syntax the same way (a trailing space trimmed, a # comment, a blank
// line).
func Lists(vcs vcs.VCS, root, content string) map[string]bool {
	return vcs.IgnoredBy(root, content)
}
