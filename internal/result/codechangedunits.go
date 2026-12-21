package result

import (
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/toddignore"
)

// CodeChangedUnits are DirtyUnits less the tests of each test file whose
// code is the same as at b (cycle.SameCode, Q85): an edit that changes no
// code changes no test of the file (#1542). A file new since b keeps its
// tests: it has no shape there.
func CodeChangedUnits(l lang.Language, root string, b cycle.Base, files map[string]string, m lang.CoverageMap) []lang.UnitID {
	changed := cycle.ChangedSince(toddignore.VCS, l, root, b, lang.Test)
	for f, content := range files {
		if l.Classify(f) == lang.Test {
			changed[f] = content
		}
	}
	var units []lang.UnitID
	for f, content := range changed {
		old, _ := b.File(root, f) // a new file: none
		if !cycle.SameCode(l, old, []byte(content)) {
			tests, _ := l.Tests([]byte(content)) // unreadable: it does not build either
			for name := range tests {
				units = append(units, lang.UnitID{testedit.PackageOf(m, f), name})
			}
		}
	}
	return units
}
