package cycle

import (
	"maps"
	"slices"
	"strings"
)

// maxEdits bounds the edits lineDiff searches for (#555): its trace grows
// with their square. Past it every line counts as changed. todd's history
// needs at most 347.
const maxEdits = 1000

// lineDiff marks the lines of old that new removes and the lines of new it
// adds, as git's diff does: Myers, then git's sliding (xdl_change_compact
// without the indent heuristic). A line keeps its newline, so a last line
// without one differs from the same line with one.
func lineDiff(old, new string) (removed, added []bool) {
	a, b := slices.Collect(strings.Lines(old)), slices.Collect(strings.Lines(new))
	removed, added = myers(a, b)
	compact(a, removed, added)
	compact(b, added, removed)
	return removed, added
}

// down is whether Myers reaches diagonal k at d edits from k+1, by adding a
// line of b.
func down(v map[int]int, k, d int) bool {
	return k == -d || v[k-1] < v[k+1]
}

// myers marks the lines of a and b a shortest edit script removes and adds,
// or every line past maxEdits.
func myers(a, b []string) (da, db []bool) {
	da, db = make([]bool, len(a)), make([]bool, len(b))
	v := map[int]int{}
	var trace []map[int]int
	for d := 0; d <= maxEdits; d++ {
		for k := -d; k <= d; k += 2 {
			x := v[k-1] + 1
			if down(v, k, d) {
				x = v[k+1]
			}
			y := x - k
			for x < len(a) && y < len(b) && a[x] == b[y] {
				x, y = x+1, y+1
			}
			v[k] = x
			if x >= len(a) && y >= len(b) {
				back(trace, k, da, db)
				return da, db
			}
		}
		trace = append(trace, maps.Clone(v))
	}
	for i := range da {
		da[i] = true
	}
	for i := range db {
		db[i] = true
	}
	return da, db
}

// back walks trace from diagonal k to the start and marks each edit.
func back(trace []map[int]int, k int, da, db []bool) {
	for d := len(trace); d > 0; d-- {
		prev := trace[d-1]
		if down(prev, k, d) {
			k++
			db[prev[k]-k] = true
		} else {
			k--
			da[prev[k]] = true
		}
	}
}

// group is a run of changed lines, [start, end), in one file.
type group struct {
	recs       []string
	chg        []bool
	start, end int
}

func (g *group) grow() {
	for g.end < len(g.chg) && g.chg[g.end] {
		g.end++
	}
	for g.start > 0 && g.chg[g.start-1] {
		g.start--
	}
}

func (g *group) next() bool {
	if g.end == len(g.chg) {
		return false
	}
	g.start = g.end + 1
	g.end = g.start
	g.grow()
	return true
}

// previous moves to the group before. It is only called on the other
// file's group while this file's group has a kept line before it, so the
// other one has one too.
func (g *group) previous() {
	g.start--
	g.end = g.start
	g.grow()
}

// down slides the group one line down when its first line equals the line
// after it.
func (g *group) down() bool {
	if g.end == len(g.chg) || g.recs[g.start] != g.recs[g.end] {
		return false
	}
	g.chg[g.start], g.chg[g.end] = false, true
	g.start++
	g.grow()
	return true
}

// up slides the group one line up when its last line equals the line
// before it.
func (g *group) up() bool {
	if g.start == 0 || g.recs[g.start-1] != g.recs[g.end-1] {
		return false
	}
	g.start--
	g.end--
	g.chg[g.start], g.chg[g.end] = true, false
	g.grow()
	return true
}

// compact slides each group of changed lines in recs as git does: as far
// down as it goes, then back up to end next to a change in the other file
// if it passed one. other's groups are walked alongside.
func compact(recs []string, chg, other []bool) {
	g, o := &group{recs: recs, chg: chg}, &group{chg: other}
	g.grow()
	o.grow()
	for {
		if g.start < g.end {
			for g.up() {
				o.previous()
			}
			aligned := o.start < o.end
			for g.down() {
				o.next()
				aligned = aligned || o.start < o.end
			}
			for aligned && o.start == o.end {
				g.up()
				o.previous()
			}
		}
		if !g.next() {
			return
		}
		o.next()
	}
}
