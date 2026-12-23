package refactor

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs"
)

// mapWayOut is the way out a todd-error about the last green's map names
// (Q135, #1689) for an edit of file, by the code files changed since then,
// or the other files if no code file is: back at the last green, an edit is
// judged against the tree on disk and reads no such map. A step that changes
// production or a second file needs that map (one edit covers one file, so
// the next one may start from amber or red), and the next green production
// edit writes it.
func mapWayOut(vcs vcs.VCS, l lang.Language, root, file string, since cycle.Base) string {
	changed := since.ChangedBy(vcs, root)
	var files []string
	for _, f := range changed {
		if l.Classify(f) != lang.Other {
			files = append(files, f)
		}
	}
	if len(files) == 0 {
		files = changed
	}
	then := "make a green edit that changes production code, more than its comments (it maps the tree again), then make the change again"
	if l.Classify(file) != lang.Production && slices.Equal(files, []string{filepath.ToSlash(file)}) {
		then = "make the whole change in one edit"
	}
	return ": put " + strings.Join(files, " ") + " back to the last green's content (git checkout HEAD -- <file>, if that content is committed; delete a file that is new since then), then " + then + " (#1689)"
}
