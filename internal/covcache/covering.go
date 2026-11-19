package covcache

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// RanBy are the lines (file -> lines) that the units of package pkg ran
// whose top-level test is one of tests, data sets included, or all units of
// pkg if tests is nil (#180).
func RanBy(units []lang.Unit, pkg string, tests []string) map[string]map[int]bool {
	out := map[string]map[int]bool{}
	for _, u := range units {
		top, _, _ := strings.Cut(u.Test, "/")
		if u.Package != pkg || tests != nil && !slices.Contains(tests, top) {
			continue
		}
		for _, b := range u.Ran {
			f := filepath.Clean(b.File)
			if out[f] == nil {
				out[f] = map[int]bool{}
			}
			for line := b.From; line <= b.To; line++ {
				out[f][line] = true
			}
		}
	}
	return out
}

// Reaching are the top-level tests of package pkg whose units ran a block
// that starts on one of lines of file, each once (#224, #298): the tests
// that reach a helper there.
func Reaching(units []lang.Unit, pkg, file string, lines map[int]bool) []string {
	var out []string
	for _, u := range units {
		top, _, _ := strings.Cut(u.Test, "/")
		for _, b := range u.Ran {
			if u.Package == pkg && filepath.Clean(b.File) == filepath.Clean(file) && lines[b.From] && !slices.Contains(out, top) {
				out = append(out, top)
			}
		}
	}
	return out
}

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

// Green says the tree that map m maps is green: some unit ran and none
// failed (#193).
func Green(m lang.CoverageMap) bool {
	for _, u := range m.Units {
		if u.Failed {
			return false
		}
	}
	return len(m.Units) > 0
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

// Unrun are the start lines, in order, of the statements on changed lines
// of file (nil: every line) that no unit ran (#260); stmts maps a line to
// its statement's start line (lang's StatementLines).
func Unrun(units []lang.Unit, file string, changed map[int]bool, stmts map[int]int) []int {
	starts := map[int]bool{}
	for line, start := range stmts {
		if changed == nil || changed[line] {
			starts[start] = true
		}
	}
	var out []int
	for _, s := range slices.Sorted(maps.Keys(starts)) {
		if len(Covering(units, lang.Mutant{File: file, Line: s})) == 0 {
			out = append(out, s)
		}
	}
	return out
}

// Plan is how one mutant meets the project's tests (#118, #230, Q68).
type Plan struct {
	Skip  bool        // no unit ran the mutant's line: it survives without a run
	Alone []lang.Unit // the unit that last detected it, run first by itself
	Rest  []lang.Unit // run next; nil: all tests
	Among []lang.Unit // the units Rest runs, to tell the one that detects it
}

// PlanFor plans mutant m against map cov; killer last detected m. A mutant
// in an embedded file meets all tests: a copy of it may run where coverage
// cannot see.
func PlanFor(cov lang.CoverageMap, m lang.Mutant, killer [2]string) Plan {
	return PlanAgainst(cov, m, Covering(cov.Units, m), killer)
}

// PlanAgainst is PlanFor with the units covering m given (#852): those of
// the lines standing for it, when it has none of its own.
func PlanAgainst(cov lang.CoverageMap, m lang.Mutant, covering []lang.Unit, killer [2]string) Plan {
	p := Plan{Rest: covering, Among: covering}
	switch {
	case slices.Contains(cov.Embedded, filepath.Clean(m.File)):
		p.Rest, p.Among = nil, cov.Units
	case len(covering) == 0:
		return Plan{Skip: true}
	}
	if k := slices.IndexFunc(p.Among, func(u lang.Unit) bool { return [2]string{u.Package, u.Test} == killer }); k >= 0 && (len(p.Among) > 1 || p.Rest == nil) { // others to run after it (#637)
		p.Alone = p.Among[k : k+1]
		p.Among = slices.Delete(slices.Clone(p.Among), k, k+1)
		if p.Rest != nil {
			p.Rest = p.Among
		}
	}
	return p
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
