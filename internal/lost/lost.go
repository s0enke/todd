// Package lost confirms the mutants a test edit lost (#410): mutago counts a
// mutant that timed out as killed, so a mutant the tests before the edit
// killed runs again through todd's own runs, which know a timeout.
package lost

import (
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
