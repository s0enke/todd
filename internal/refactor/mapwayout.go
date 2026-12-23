package refactor

import (
	"strings"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs"
)

// mapWayOut is the way out a todd-error about the last green's map names
// (Q135, #1689), by the code files changed since then: back at the last
// green, an edit is judged against the tree on disk and reads no such map.
// A step with production changed too needs that map, and the next green
// production edit writes it.
func mapWayOut(vcs vcs.VCS, l lang.Language, root string, since cycle.Base) string {
	var files []string
	then := "make the whole change in one edit"
	for _, f := range since.ChangedBy(vcs, root) {
		kind := l.Classify(f)
		if kind == lang.Other {
			continue
		}
		files = append(files, f)
		if kind == lang.Production {
			then = "make a green edit of production code (it maps the tree again), then make the change again"
		}
	}
	return ": put " + strings.Join(files, " ") + " back to the last green's content (git checkout HEAD -- <file>, if that content is committed), then " + then + " (#1689)"
}
