package check

import (
	"cmp"
	"os"
	"slices"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/vcs"
)

// changedTestUnits are the code-changed tests since b, with files set
// (result.CodeChangedTests), each with its package: the one m has for its
// file's dir, else the one l names (#1917), else "", not known.
func changedTestUnits(vcs vcs.VCS, l lang.Language, c runner.Config, root string, b cycle.Base, files map[string]string, m lang.CoverageMap) []lang.UnitID {
	tests := result.CodeChangedTests(vcs, l, root, b, files)
	var unmapped []string
	for f := range tests {
		if testedit.PackageOf(m, f) == "" {
			unmapped = append(unmapped, f)
		}
	}
	slices.Sort(unmapped)
	named := testFilePackages(vcs, l, c, root, files, unmapped)
	var units []lang.UnitID
	for f, names := range tests {
		for _, name := range names {
			units = append(units, lang.UnitID{cmp.Or(testedit.PackageOf(m, f), named[f]), name})
		}
	}
	return units
}

// testFilePackages are the packages l names for these test files of the tree
// in root with files set; one it does not know is absent. None is known if l
// does not name them (lang.TestFilePackager), or its command fails, times out
// or does not parse.
func testFilePackages(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, tests []string) map[string]string {
	p, ok := l.(lang.TestFilePackager)
	if !ok || len(tests) == 0 {
		return nil
	}
	var stdout []byte
	if argv := p.TestFilePackagesCommand(tests); argv != nil {
		shadow, problem := runner.ShadowWith(vcs, root, files, runner.VendorOf(l)...)
		if problem != "" {
			return nil
		}
		defer func() { _ = os.RemoveAll(shadow) }()
		out, exit, timedOut, err := c.List(shadow, argv)
		if err != nil || exit != 0 || timedOut {
			return nil
		}
		stdout = out
	}
	pkgs, err := p.ParseTestFilePackages(tests, stdout)
	if err != nil {
		return nil
	}
	return pkgs
}
