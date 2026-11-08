// Package added judges a test edit that only adds tests (Q58, #97): which
// mutants the added tests detect that no test detected before it.
package added

import (
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// Kills are the mutants, of mutants, that an added test detects after the
// edit and no test detected before it (Q58). units(m) are the added tests
// that ran m's line after the edit; caught says which mutants they detect
// on the tree after it; survive keeps the mutants no test detects on the
// tree before it. The added tests run first, the old tests only on what
// they detect (#445): adding a test does not change what an old test
// detects (order-dependent tests are not guarded, Q62), so a mutant only an
// old test detects after the edit was detected before it.
func Kills(mutants []lang.Mutant, units func(lang.Mutant) []lang.Unit, caught func([]lang.Mutant, func(lang.Mutant) []lang.Unit) ([]bool, string), survive func([]lang.Mutant) ([]lang.Mutant, string)) ([]lang.Mutant, string) {
	ran := slices.DeleteFunc(slices.Clone(mutants), func(m lang.Mutant) bool { return len(units(m)) == 0 })
	hit, problem := caught(ran, units)
	if problem != "" {
		return nil, problem
	}
	var detected []lang.Mutant
	for i, m := range ran {
		if hit[i] {
			detected = append(detected, m)
		}
	}
	if len(detected) == 0 {
		return nil, ""
	}
	return survive(detected)
}

// Units are the units among covering that run one of tests (by top-level
// name) in package pkg.
func Units(covering []lang.Unit, pkg string, tests []string) []lang.Unit {
	var out []lang.Unit
	for _, u := range covering {
		top, _, _ := strings.Cut(u.Test, "/")
		if u.Package == pkg && slices.Contains(tests, top) {
			out = append(out, u)
		}
	}
	return out
}
