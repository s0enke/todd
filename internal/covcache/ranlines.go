package covcache

import "github.com/s0enke/todd/internal/lang"

// RanLines are the units (package, test) that ran one of lines of file: a
// block of theirs there holds it (#1000).
func RanLines(units []lang.Unit, file string, lines map[int]bool) map[[2]string]bool {
	ran := map[[2]string]bool{}
	for _, u := range units {
		for _, b := range u.Ran {
			for l := range lines {
				if b.File == file && b.From <= l && l <= b.To {
					ran[[2]string{u.Package, u.Test}] = true
				}
			}
		}
	}
	return ran
}
