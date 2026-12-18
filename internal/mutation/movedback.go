package mutation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// MovedBack moves m, a mutant of a file that is old with lines deleted
// (kept: each line of old kept with its line in that file, as lang.Keeper
// says), back to old (#1028): its lines from its first change to its
// last, as a context line outside them may have lost a neighbour old has.
// The kept lines among them place the rest, so a comment line Kept has no
// entry for moves with them (#1494). Each hunk moves on its own, by its own
// kept lines (#1502). Not ok unless they place them alike, inside old, and
// each line it removes or keeps there is in old as it is.
func MovedBack(m lang.Mutant, old string, kept map[int]int) (lang.Mutant, bool) {
	back := map[int]int{}
	for o, n := range kept {
		back[n] = o
	}
	var hunks [][]string // each hunk's lines after its header
	var starts []int     // each hunk's first line in the file
	for _, d := range strings.SplitAfter(m.Diff, "\n") {
		switch {
		case strings.HasPrefix(d, "@@ "):
			var at int
			if _, err := fmt.Sscanf(d, "@@ -%d", &at); err != nil || at < 1 {
				return lang.Mutant{}, false
			}
			hunks, starts = append(hunks, nil), append(starts, at)
		case hunks != nil: // not the file names before the first hunk
			hunks[len(hunks)-1] = append(hunks[len(hunks)-1], d)
		}
	}
	if hunks == nil {
		return lang.Mutant{}, false
	}
	lines := strings.SplitAfter(old, "\n")
	var diff strings.Builder
	shift := 0 // the lines the hunks so far add, less those they remove
	for i, h := range hunks {
		from, span, ok := movedHunk(h, starts[i], back, lines)
		if !ok {
			return lang.Mutant{}, false
		}
		fmt.Fprintf(&diff, "@@ -%d +%d @@\n", from, from+shift)
		for _, d := range span {
			diff.WriteString(d)
			switch d[0] {
			case '+':
				shift++
			case '-':
				shift--
			}
		}
	}
	m.Line = back[m.Line]
	m.Diff = diff.String()
	return m, true
}

// movedHunk moves the hunk h, which starts at line at of the file, back to
// old (lines) as MovedBack does: its lines from its first change to its
// last (span), from old's line from. Without a kept line among them, as
// when it only drops a comment line, span takes in the context lines up to
// the nearest kept one.
func movedHunk(h []string, at int, back map[int]int, lines []string) (from int, span []string, ok bool) {
	var pre, held []string         // context lines before its first change; since its last
	var ats, preAts, heldAts []int // the file's line of each line of span (pre, held) it removes or keeps
	for _, d := range h {
		switch {
		case strings.HasPrefix(d, " "):
			if span != nil {
				held, heldAts = append(held, d), append(heldAts, at)
			} else {
				pre, preAts = append(pre, d), append(preAts, at)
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
	if span == nil { // a hunk without a change
		return
	}
	known := func(a int) bool {
		_, in := back[a]
		return in
	}
	if !slices.ContainsFunc(ats, known) {
		span, ats = widened(span, ats, pre, preAts, held, heldAts, known)
	}
	var placed bool // from: old's line of span's first line it removes or keeps
	for i, a := range ats {
		if o, in := back[a]; in {
			if placed && o-i != from {
				return
			}
			from, placed = o-i, true
		}
	}
	if from < 1 {
		return
	}
	o := from
	for _, d := range span {
		if d[0] == '+' {
			continue
		}
		if lines[o-1] != d[1:] {
			return
		}
		o++
	}
	return from, span, true
}

// widened adds to span (ats) the context lines up to the nearest known
// one, before it (pre) or after it (held): the one before on a tie, or when
// none after is known.
func widened(span []string, ats []int, pre []string, preAts []int, held []string, heldAts []int, known func(int) bool) ([]string, []int) {
	b := len(pre) - 1 // the nearest known context line before span
	for b >= 0 && !known(preAts[b]) {
		b--
	}
	a := 0 // the nearest known context line after span
	for a < len(held) && !known(heldAts[a]) {
		a++
	}
	switch {
	case b >= 0 && (a == len(held) || len(pre)-b <= a+1):
		return append(pre[b:], span...), append(preAts[b:], ats...)
	case a < len(held):
		return append(span, held[:a+1]...), append(ats, heldAts[:a+1]...)
	}
	return span, ats
}
