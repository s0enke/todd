package cycle

import (
	"maps"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// Target is what to mutate in one package: these functions, or the whole
// package.
type Target struct {
	Funcs []string
	Whole bool
}

// Scope is what the cycle's production changes ask the mutation tool to
// mutate (Q33, Q61): a target per package, none for a package whose changes
// only delete lines, and the changed lines per file (nil: all) that
// survivors are counted on.
type Scope struct {
	Packages map[string]Target
	Lines    map[string]map[int]bool
}

// Changed says mutant m sits on a changed line: its file is in the scope
// and the line changed, or every line counts (a new file).
func (s Scope) Changed(m lang.Mutant) bool {
	changed, ok := s.Lines[filepath.Clean(m.File)]
	return ok && (changed == nil || changed[m.Line])
}

// ScopeOf is the scope of the cycle's production changes since HEAD, with
// file set to content. Files count in path order.
func ScopeOf(l lang.Language, root, file, content string) (Scope, string) {
	s := Scope{Packages: map[string]Target{}, Lines: map[string]map[int]bool{}}
	files := ChangedProduction(l, root, file, content)
	for _, f := range slices.Sorted(maps.Keys(files)) {
		changed, problem := ChangedLines(root, f, files[f])
		if problem != "" {
			return Scope{}, problem
		}
		s.Lines[f] = changed
		// Only deleted lines leave none for a mutant to survive on.
		if changed == nil || len(changed) > 0 {
			names, _ := l.ChangedFuncs([]byte(files[f]), changed) // unreadable: nil, the whole package
			pkg := filepath.Dir(f)
			t := s.Packages[pkg]
			t = Target{Funcs: append(t.Funcs, names...), Whole: t.Whole || names == nil}
			if t.Whole {
				t.Funcs = nil // every function
			}
			s.Packages[pkg] = t
		}
	}
	return s, ""
}
