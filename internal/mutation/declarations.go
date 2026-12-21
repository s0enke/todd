package mutation

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// DeclarationMutants are the mutants of dirs, listed whole, that a test
// edit's tests (tests of package pkg, by top-level name) reach only
// through the lines standing for their line (#855, Q102): a declaration
// they name or whose uses they run. A mutant on a line they ran themselves
// is left to the edit's own mutation run. The lines of dirs' files are
// asked first, so only a dir holding a line they reach is listed (#911).
// No standing answer: none, and nothing listed.
func DeclarationMutants(vcs vcs.VCS, l lang.Language, c runner.Config, root string, cov lang.CoverageMap, dirs []string, pkg string, tests []string) ([]lang.Mutant, string) {
	standing := runner.Standing(vcs, l, c, root, nil)
	if standing == nil {
		return nil, ""
	}
	ran := covcache.RanBy(cov.Units, pkg, tests)
	var lines []lang.Line
	of := map[lang.Line]string{} // the dir of each line
	for _, dir := range dirs {
		entries, _ := os.ReadDir(filepath.Join(root, dir)) // unlistable: no line to ask about
		for _, e := range entries {
			f := filepath.Join(dir, e.Name())
			src, _ := os.ReadFile(filepath.Join(root, f)) // a dir or unreadable: no lines
			n := 0
			for range bytes.Lines(src) {
				n++
				if line := (lang.Line{File: f, Line: n}); !ran[f][n] {
					lines = append(lines, line)
					of[line] = dir
				}
			}
		}
	}
	covering, _, err := covcache.CoveringTests(cov, lines, standing)
	if err != nil {
		return nil, "todd could not tell which lines stand for the declarations the edited tests reach (" + err.Error() + ")"
	}
	reached, held := map[lang.Line]bool{}, map[string]bool{}
	for _, line := range lines {
		if slices.ContainsFunc(covering[line], func(u lang.Unit) bool {
			return u.Package == pkg && slices.Contains(tests, lang.TopTest(u.Test))
		}) {
			reached[line], held[of[line]] = true, true
		}
	}
	var out []lang.Mutant
	for _, dir := range dirs {
		if held[dir] {
			ms, problem := List(vcs, l, c, root, nil, dir, nil)
			if problem != "" {
				return nil, problem
			}
			for _, m := range ms {
				src, _ := os.ReadFile(filepath.Join(root, m.File)) // unreadable: it does not build either
				at := AtStatement(l, src, m)
				if reached[lang.Line{File: filepath.Clean(at.File), Line: at.Line}] {
					out = append(out, m)
				}
			}
		}
	}
	return out, ""
}
