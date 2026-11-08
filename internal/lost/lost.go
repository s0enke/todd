// Package lost confirms the mutants a test edit lost (#410): mutago counts a
// mutant that timed out as killed, so a mutant the tests before the edit
// killed runs again through todd's own runs, which know a timeout.
package lost

import (
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// Confirmed are the mutants of lost that the tests before the edit catch
// again (caught, one result per mutant, units the tests to run for each).
// A mutant with no tests to run keeps mutago's kill: it stays lost.
func Confirmed(lost []lang.Mutant, units func(lang.Mutant) []lang.Unit, caught func([]lang.Mutant, func(lang.Mutant) []lang.Unit) ([]bool, string)) ([]lang.Mutant, string) {
	ran := slices.DeleteFunc(slices.Clone(lost), func(m lang.Mutant) bool { return len(units(m)) == 0 })
	hit, problem := caught(ran, units)
	if problem != "" {
		return nil, problem
	}
	var confirmed []lang.Mutant
	for _, m := range lost {
		if i := slices.Index(ran, m); i < 0 || hit[i] {
			confirmed = append(confirmed, m)
		}
	}
	return confirmed, ""
}

// Rerun confirms the mutants a test edit lost, those detected before it
// (was) and missed after it, with the tests of the package in dir from the
// coverage map cov, as the mutation tool ran them.
func Rerun(missed, was map[lang.Mutant]bool, cov lang.CoverageMap, dir string, caught func([]lang.Mutant, func(lang.Mutant) []lang.Unit) ([]bool, string)) (map[lang.Mutant]bool, string) {
	var gone []lang.Mutant
	for m := range missed {
		if was[m] {
			gone = append(gone, m)
		}
	}
	var units []lang.Unit
	for _, u := range cov.Units {
		if cov.Packages[u.Package] == filepath.ToSlash(dir) {
			units = append(units, u)
		}
	}
	confirmed, problem := Confirmed(gone, func(lang.Mutant) []lang.Unit { return units }, caught)
	kept := map[lang.Mutant]bool{}
	for _, m := range confirmed {
		kept[m] = true
	}
	return kept, problem
}
