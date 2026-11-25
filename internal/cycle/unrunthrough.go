package cycle

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
)

// UnrunThrough is Unrun with the changed lines outside statements whose
// declarations no test reaches (Q102, #853): standing gives lines for
// them, and no unit of cov ran any. In a file a copy may run unseen, every
// changed line counts so, a statement too (Q105, #920). It asks standing
// only for such lines, and only if no statement is unrun: the deny stands
// either way.
func UnrunThrough(l lang.Language, scope Scope, cov lang.CoverageMap, files map[string]string, standing func([]lang.Line) (map[lang.Line]lang.Stand, error)) ([]string, string) {
	if unrun := Unrun(l, scope, cov, files); len(unrun) > 0 {
		return unrun, ""
	}
	var lines []lang.Line
	for _, f := range slices.Sorted(maps.Keys(scope.Lines)) {
		stmts, _ := l.StatementLines([]byte(files[f])) // unreadable: it does not build either
		if slices.Contains(cov.Unseen, f) {
			stmts = nil
		}
		changed := scope.Lines[f]
		if changed == nil { // a new file: every line
			changed = map[int]bool{}
			for n := range strings.Count(files[f], "\n") + 1 {
				changed[n+1] = true
			}
		}
		for _, n := range slices.Sorted(maps.Keys(changed)) {
			if _, ok := stmts[n]; !ok {
				lines = append(lines, lang.Line{File: f, Line: n})
			}
		}
	}
	covering, _, err := covcache.CoveringTests(cov, lines, standing)
	if err != nil {
		return nil, "todd could not tell what the changed declarations stand for (" + err.Error() + ")"
	}
	var unrun []string
	for _, line := range lines {
		if units, ok := covering[line]; ok && len(units) == 0 {
			unrun = append(unrun, fmt.Sprintf("%s:%d", line.File, line.Line))
		}
	}
	return unrun, ""
}
