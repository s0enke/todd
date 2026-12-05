package covcache

import "github.com/s0enke/todd/internal/lang"

// Kept is m moved through an edit of file that only deletes (#1026): each
// line a unit ran there goes to the line kept says it was kept at, one
// line per block, and a line kept lacks leaves. Other files' blocks stay.
func Kept(m lang.CoverageMap, file string, kept map[int]int) lang.CoverageMap {
	return m
}
