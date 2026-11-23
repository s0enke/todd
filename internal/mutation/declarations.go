package mutation

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// DeclarationMutants are the mutants of dirs, listed whole, that a test
// edit's tests (tests of package pkg, by top-level name) reach only
// through the lines standing for their line (#855, Q102): a declaration
// they name or whose uses they run. A mutant on a line they ran
// themselves is left to the edit's own mutation run. No standing answer:
// none, and nothing listed.
func DeclarationMutants(l lang.Language, c runner.Config, root string, cov lang.CoverageMap, dirs []string, pkg string, tests []string) ([]lang.Mutant, string) {
	standing := runner.Standing(l, c, root, nil)
	if standing == nil {
		return nil, ""
	}
	ran := covcache.RanBy(cov.Units, pkg, tests)
	var candidates []lang.Mutant
	var lines []lang.Line
	for _, dir := range dirs {
		ms, problem := List(l, c, root, nil, dir, nil)
		if problem != "" {
			return nil, problem
		}
		for _, m := range ms {
			src, _ := os.ReadFile(filepath.Join(root, m.File)) // unreadable: it does not build either
			at := AtStatement(l, src, m)
			line := lang.Line{File: filepath.Clean(at.File), Line: at.Line}
			if !ran[line.File][line.Line] {
				candidates = append(candidates, m)
				lines = append(lines, line)
			}
		}
	}
	covering, _, err := covcache.CoveringTests(cov, lines, standing)
	if err != nil {
		return nil, "todd could not tell which lines stand for the declarations the edited tests reach (" + err.Error() + ")"
	}
	var out []lang.Mutant
	for i, m := range candidates {
		if slices.ContainsFunc(covering[lines[i]], func(u lang.Unit) bool {
			top, _, _ := strings.Cut(u.Test, "/")
			return u.Package == pkg && slices.Contains(tests, top)
		}) {
			out = append(out, m)
		}
	}
	return out, ""
}
