// Package added judges a test edit that only adds tests (Q58, #97): which
// mutants the added tests detect that no test of their own package
// detected before it (#623).
package added

import (
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// Kills are the mutants, of mutants (those no test of the added tests' own
// package detected, pass 1), that an added test detects after the edit
// (Q58; #623: no run of the project's tests, pass 2). units(m) are the
// added tests that ran m's line after the edit; caught says which mutants
// they detect on the tree after it.
func Kills(mutants []lang.Mutant, units func(lang.Mutant) []lang.Unit, caught func([]lang.Mutant, func(lang.Mutant) []lang.Unit) ([]bool, string)) ([]lang.Mutant, string) {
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
	return detected, ""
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
