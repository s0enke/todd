package check

import (
	"cmp"
	"slices"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/vcs"
)

// changedUnits are the code-changed tests since b, with files set
// (result.CodeChangedTests), each with its package: the one m has for its
// file's dir, else the one l names (#1917), else "", not known.
func changedUnits(vcs vcs.VCS, l lang.Language, root string, b cycle.Base, files map[string]string, m lang.CoverageMap) []lang.UnitID {
	tests := result.CodeChangedTests(vcs, l, root, b, files)
	var unmapped []string
	for f := range tests {
		if testedit.PackageOf(m, f) == "" {
			unmapped = append(unmapped, f)
		}
	}
	slices.Sort(unmapped)
	named := testFilePackages(l, unmapped)
	var units []lang.UnitID
	for f, names := range tests {
		for _, name := range names {
			units = append(units, lang.UnitID{cmp.Or(testedit.PackageOf(m, f), named[f]), name})
		}
	}
	return units
}

// testFilePackages are the packages l names for these test files; one it does
// not know is absent, each if l does not name them (lang.TestFilePackager).
func testFilePackages(l lang.Language, files []string) map[string]string {
	p, ok := l.(lang.TestFilePackager)
	if !ok {
		return nil
	}
	p.TestFilePackagesCommand(files)
	pkgs, _ := p.ParseTestFilePackages(files, nil)
	return pkgs
}
