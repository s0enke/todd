package refactor

import (
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testedit"
)

// answeredRun is a lastGreenRun whose pass one ran already and left missed:
// it only filters them (#1799).
type answeredRun struct {
	lastGreenRun
	missed []lang.Mutant
}

func (r answeredRun) passOne(_ map[string]cycle.Target, _ lang.Language, _ runner.Config, _ string, _ map[string]string, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	var left []lang.Mutant
	for _, m := range r.missed {
		if keep(m) {
			left = append(left, m)
		}
	}
	return left, ""
}

// sharedRun is mutator with one pass one for all of edits, so a package
// that the tests of two of them ran runs once (#1799): its targets are
// theirs by cov, on the tree with edited set. It is mutator itself for one
// edit, which shares nothing, and when that pass one has a problem.
func sharedRun(mutator lastGreenRun, l lang.Language, c runner.Config, root string, edited map[string]string, cov lang.CoverageMap, edits []editedTests) lastGreenRun {
	if len(edits) < 2 {
		return mutator
	}
	targets, after := ranByEdits(edited, edits, l, root, cov)
	missed, problem := mutator.passOne(targets, l, c, root, after, func(lang.Mutant) bool { return true })
	if problem != "" { // each file runs its own: a later file's problem must not hide an earlier file's verdict
		return mutator
	}
	return answeredRun{lastGreenRun: mutator, missed: missed}
}

// ranByEdits is what the tests of edits ran by cov, one target for each
// package, and edited with the sources of that code.
func ranByEdits(edited map[string]string, edits []editedTests, l lang.Language, root string, cov lang.CoverageMap) (map[string]cycle.Target, map[string]string) {
	targets, after := map[string]cycle.Target{}, maps.Clone(edited)
	for _, e := range edits {
		ran, sources := testedit.RanTargetsIn(l, root, cov, e.pkg, e.tests, edited)
		maps.Copy(after, sources)
		for dir, t := range ran {
			if u, ok := targets[dir]; ok {
				t = joined(u, t)
			}
			targets[dir] = t
		}
	}
	return targets, after
}

// joined is the target of both t and u, targets of one package: one that
// names no function is the whole package.
func joined(t, u cycle.Target) cycle.Target {
	if len(t.Funcs) == 0 || len(u.Funcs) == 0 {
		return cycle.Target{Whole: true}
	}
	funcs := slices.Concat(t.Funcs, u.Funcs)
	slices.Sort(funcs)
	return cycle.Target{Funcs: slices.Compact(funcs)}
}
