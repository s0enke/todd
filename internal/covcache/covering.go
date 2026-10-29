package covcache

import (
	"path/filepath"

	"github.com/s0enke/todd/internal/lang"
)

// Covering are the units that ran the line of mutant m.
func Covering(units []lang.Unit, m lang.Mutant) []lang.Unit {
	var out []lang.Unit
	for _, u := range units {
		if u.Failed || ranLine(u.Ran, m) {
			out = append(out, u)
		}
	}
	return out
}

// FirstFailed is the first of units that failed in results, or zero.
func FirstFailed(units []lang.Unit, results map[[2]string]bool) [2]string {
	for _, u := range units {
		if passed, ok := results[[2]string{u.Package, u.Test}]; ok && !passed {
			return [2]string{u.Package, u.Test}
		}
	}
	return [2]string{}
}

// ranLine says whether blocks hold the line of mutant m.
func ranLine(blocks []lang.Block, m lang.Mutant) bool {
	for _, b := range blocks {
		if filepath.Clean(b.File) == filepath.Clean(m.File) && b.From <= m.Line && m.Line <= b.To {
			return true
		}
	}
	return false
}
