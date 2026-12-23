package refactor

import (
	"path/filepath"
	"strings"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs"
)

// mapWayOut is the way out a todd-error about the last green's map names
// (Q135, #1689) for an edit of file, by the code files changed since then,
// or the other files if no code file is: back at the last green, an edit is
// judged against the tree on disk and reads no such map. A step that changes
// production or a second code file needs that map (one edit covers one file,
// so the next one starts from amber), and the next green production edit
// writes it.
func mapWayOut(vcs vcs.VCS, l lang.Language, root, file string, since cycle.Base) string {
	changed := since.ChangedBy(vcs, root)
	var files []string
	needsMap := l.Classify(file) == lang.Production
	for _, f := range changed {
		if l.Classify(f) == lang.Other {
			continue
		}
		files = append(files, f)
		needsMap = needsMap || f != filepath.ToSlash(file)
	}
	if len(files) == 0 {
		files = changed
	}
	then := "make the whole change in one edit"
	if needsMap {
		then = "make a green edit that changes production code, more than its comments (it maps the tree again), then make the change again"
	}
	return ": put " + strings.Join(files, " ") + " back to the last green's content (git checkout HEAD -- <file>, if that content is committed), then " + then + " (#1689)"
}
