package covcache

import "github.com/s0enke/todd/internal/lang"

// Kept is m moved through an edit of file that only deletes (#1026): each
// line a unit ran there goes to the line kept says it was kept at, one
// line per block, and a line kept lacks leaves. Other files' blocks stay.
func Kept(m lang.CoverageMap, file string, kept map[int]int) lang.CoverageMap {
	out := m
	out.Units = nil
	for _, u := range m.Units {
		var ran []lang.Block
		for _, b := range u.Ran {
			if b.File != file {
				ran = append(ran, b)
			} else {
				for l := b.From; l <= b.To; l++ {
					if n, ok := kept[l]; ok {
						ran = append(ran, lang.Block{File: file, From: n, To: n, Child: b.Child})
					}
				}
			}
		}
		u.Ran = ran
		out.Units = append(out.Units, u)
	}
	return out
}
