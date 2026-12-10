package cycle

// maxEdits bounds the edits lineDiff searches for (#555): its trace grows
// with their square. Past it every line counts as changed. todd's history
// needs at most 347.
const maxEdits = 1000

// lineDiff marks the lines of old that new removes and the lines of new it
// adds, as git's diff does: Myers, then git's sliding (xdl_change_compact
// without the indent heuristic). A line keeps its newline, so a last line
// without one differs from the same line with one.
func lineDiff(old, new string) (removed, added []bool) {
	return nil, nil
}
