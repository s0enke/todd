package mutation

import (
	"fmt"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// MovedBack moves m, a mutant of a file that is old with lines deleted
// (kept: each line of old kept with its line in that file, as lang.Keeper
// says), back to old (#1028): its lines from its first change to its
// last, as a context line outside them may have lost a neighbour old has.
// The kept lines among them place the rest, so a comment line Kept has no
// entry for moves with them (#1494). Not ok unless they place them alike,
// inside old, and each line it removes or keeps there is in old as it is.
func MovedBack(m lang.Mutant, old string, kept map[int]int) (lang.Mutant, bool) {
	back := map[int]int{}
	for o, n := range kept {
		back[n] = o
	}
	var span, held []string // span: its lines from its first change; held: context lines since its last
	var ats, heldAts []int  // the file's line of each line of span (held) it removes or keeps
	at := 0                 // the diff's line in the file
	for _, d := range strings.SplitAfter(m.Diff, "\n") {
		switch {
		case strings.HasPrefix(d, "@@ "):
			_, _ = fmt.Sscanf(strings.Fields(d)[1], "-%d", &at) // none: at 0, a line no map has
		case at == 0: // the file names before the first hunk
		case strings.HasPrefix(d, " "):
			if span != nil {
				held, heldAts = append(held, d), append(heldAts, at)
			}
			at++
		case strings.HasPrefix(d, "-"), strings.HasPrefix(d, "+"):
			span, ats = append(append(span, held...), d), append(ats, heldAts...)
			held, heldAts = nil, nil
			if d[0] == '-' {
				ats = append(ats, at)
				at++
			}
		}
	}
	var from int // old's line of span's first line it removes or keeps
	var placed bool
	for i, a := range ats {
		if o, ok := back[a]; ok {
			if placed && o-i != from {
				return lang.Mutant{}, false
			}
			from, placed = o-i, true
		}
	}
	if from < 1 {
		return lang.Mutant{}, false
	}
	lines := strings.SplitAfter(old, "\n")
	o := from
	for _, d := range span {
		if d[0] == '+' {
			continue
		}
		if lines[o-1] != d[1:] {
			return lang.Mutant{}, false
		}
		o++
	}
	m.Line = back[m.Line]
	m.Diff = fmt.Sprintf("@@ -%d +%d @@\n", from, from) + strings.Join(span, "")
	return m, true
}
