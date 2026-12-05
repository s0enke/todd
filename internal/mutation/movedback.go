package mutation

import (
	"fmt"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// MovedBack moves m, a mutant of a file that is old with lines deleted
// (kept: each line of old kept with its line in that file, as lang.Keeper
// says), back to old (#1028): its changed lines only, as a context line
// may have lost a neighbour old has. Not ok unless the lines it removes
// are in old as they are, one after the other.
func MovedBack(m lang.Mutant, old string, kept map[int]int) (lang.Mutant, bool) {
	back := map[int]int{}
	for o, n := range kept {
		back[n] = o
	}
	lines := strings.SplitAfter(old, "\n")
	var changed []string
	var from int         // old's line of the first line it removes
	at, removed := 0, 0 // at: the diff's line in the file
	for _, d := range strings.SplitAfter(m.Diff, "\n") {
		switch {
		case strings.HasPrefix(d, "@@ "):
			_, _ = fmt.Sscanf(strings.Fields(d)[1], "-%d", &at) // none: at 0, a line no map has
		case at == 0: // the file names before the first hunk
		case strings.HasPrefix(d, " "):
			at++
		case strings.HasPrefix(d, "-"):
			o, ok := back[at]
			if removed == 0 {
				from = o
			}
			if !ok || o != from+removed || lines[o-1] != d[1:] {
				return lang.Mutant{}, false
			}
			at, removed = at+1, removed+1
			changed = append(changed, d)
		case strings.HasPrefix(d, "+"):
			changed = append(changed, d)
		}
	}
	if removed == 0 {
		return lang.Mutant{}, false
	}
	m.Line = back[m.Line]
	m.Diff = fmt.Sprintf("@@ -%d +%d @@\n", from, from) + strings.Join(changed, "")
	return m, true
}
