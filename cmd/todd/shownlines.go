package main

import (
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/logfile"
)

// shownLines is the Listener of a Bash call's check: it keeps the lines that
// the post hook shows to the user.
type shownLines struct{ *logfile.Lines }

// newShownLines is a Listener with no line yet.
func newShownLines() shownLines { return shownLines{logfile.NewLines()} }

// Hear keeps the line of e, unless e is the judged bracket: that line comes
// after the check, and the user sees only the lines of the check.
func (s shownLines) Hear(of domainevent.Origin, e domainevent.Event) {
	if _, ok := e.(domainevent.BashBracketJudged); !ok {
		s.Lines.Hear(of, e)
	}
}
