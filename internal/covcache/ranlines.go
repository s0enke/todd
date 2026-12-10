package covcache

import "github.com/s0enke/todd/internal/lang"

// RanLines are the units (package, test) that ran one of lines of file: a
// block of theirs there holds it (#1000).
func RanLines(units []lang.Unit, file string, lines map[int]bool) map[lang.UnitID]bool {
	ran := map[lang.UnitID]bool{}
	for _, u := range units {
		for _, b := range u.Ran {
			for l := range lines {
				if b.File == file && b.From <= l && l <= b.To {
					ran[lang.UnitID{u.Package, u.Test}] = true
				}
			}
		}
	}
	return ran
}
