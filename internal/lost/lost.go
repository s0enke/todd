// Package lost confirms the mutants a test edit lost (#410): mutago counts a
// mutant that timed out as killed, so a mutant the tests before the edit
// killed runs again through todd's own runs, which know a timeout.
package lost

import (
	"cmp"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// FirstConfirmed is the first mutant of lost that the tests before the edit
// catch again, in (file, line, id) order, or none when every one is caught
// again. One confirmed loss is enough to deny a test edit, so it stops at the
// first and the rest never run (#549). A mutant with no tests to run keeps
// mutago's kill at zero cost, so it is taken before any run.
func FirstConfirmed(lost []lang.Mutant, units func(lang.Mutant) []lang.Unit, caught func([]lang.Mutant, func(lang.Mutant) []lang.Unit) ([]bool, string)) ([]lang.Mutant, string) {
	ordered := slices.Clone(lost)
	slices.SortFunc(ordered, func(a, b lang.Mutant) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.ID, b.ID))
	})
	for _, m := range ordered {
		if len(units(m)) == 0 {
			return []lang.Mutant{m}, ""
		}
	}
	for _, m := range ordered {
		hit, problem := caught([]lang.Mutant{m}, units)
		if problem != "" {
			return nil, problem
		}
		if hit[0] {
			return []lang.Mutant{m}, ""
		}
	}
	return nil, ""
}

// Gone are the mutants a test edit lost: those detected before it (was) and
// missed after it, with the units of the package in dir from the coverage map
// cov, as the mutation tool ran them.
func Gone(missed, was map[lang.Mutant]bool, cov lang.CoverageMap, dir string) ([]lang.Mutant, []lang.Unit) {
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
	return gone, units
}
