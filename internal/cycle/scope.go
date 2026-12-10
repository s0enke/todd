package cycle

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/covcache"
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
// only delete lines or touch comments and formatting (#271), and the
// changed lines per file (nil: all) that survivors are counted on.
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

// ScopeOf is ScopeOfChanges, with a problem that is always empty since the
// line diff runs in process (#555, c116469).
func ScopeOf(l lang.Language, root string, b Base, file string, content string) (Scope, string) {
	return ScopeOfChanges(l, root, b, file, content), ""
}

// ScopeOfChanges is the scope of the cycle's production changes since b,
// with file set to content. Files count in path order.
func ScopeOfChanges(l lang.Language, root string, b Base, file string, content string) Scope {
	return ScopeOfChangedFiles(l, root, b, ChangedProduction(l, root, b, file, content))
}

// ScopeOfFiles is ScopeOfChangedFiles, with a problem that is always empty
// since the line diff runs in process (#555, c116469).
func ScopeOfFiles(l lang.Language, root string, b Base, files map[string]string) (Scope, string) {
	return ScopeOfChangedFiles(l, root, b, files), ""
}

// ScopeOfChangedFiles is the scope of files (path -> content), the cycle's
// changed production files, against b. Files count in path order.
func ScopeOfChangedFiles(l lang.Language, root string, b Base, files map[string]string) Scope {
	s := Scope{Packages: map[string]Target{}, Lines: map[string]map[int]bool{}}
	for _, f := range slices.Sorted(maps.Keys(files)) {
		changed := Changed(root, b, f, files[f])
		if head, err := b.File(root, f); err == nil {
			changed = codeLines(l, head, []byte(files[f]), changed)
		}
		s.Lines[f] = changed
		// Only deleted lines, comments or formatting leave none for a mutant
		// to survive on.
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
	return s
}

// codeLines are the changed lines that change code as the adapter's shape
// sees it (#271): with skeleton and imports as at head, only the lines of a
// function whose body changed, or a new one; comments and formatting count
// as unchanged. Otherwise, or if a version does not parse, changed.
func codeLines(l lang.Language, head, src []byte, changed map[int]bool) map[int]bool {
	was, err1 := l.Shape(head)
	is, err2 := l.Shape(src)
	if errors.Join(err1, err2) != nil || was.Skeleton != is.Skeleton || was.Imports != is.Imports {
		return changed
	}
	out := map[int]bool{}
	for k, f := range is.Funcs {
		if g, ok := was.Funcs[k]; !ok || g.Body != f.Body {
			for line := range changed {
				if f.From <= line && line <= f.To {
					out[line] = true
				}
			}
		}
	}
	return out
}

// Unrun are the statements, as file:line, on scope's changed lines that no
// unit of cov ran (#260), in the files' order; files holds their contents.
// A file a copy may run unseen has none here: UnrunThrough tells its lines
// through the lines standing for them (Q105, #920).
func Unrun(l lang.Language, scope Scope, cov lang.CoverageMap, files map[string]string) []string {
	var unrun []string
	for _, f := range slices.Sorted(maps.Keys(scope.Lines)) {
		if !slices.Contains(cov.Unseen, f) {
			stmts, _ := l.StatementLines([]byte(files[f])) // unreadable: it does not build either
			for _, line := range covcache.Unrun(cov.Units, f, scope.Lines[f], stmts) {
				unrun = append(unrun, fmt.Sprintf("%s:%d", f, line))
			}
		}
	}
	return unrun
}
