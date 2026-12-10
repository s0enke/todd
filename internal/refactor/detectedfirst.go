package refactor

import "github.com/s0enke/todd/internal/lang"

// detectedFirst is the mutants of missed, pass one's survivors after a test
// edit, that detect says the tests detected before it and pass two misses
// too (Q125, #1267): only those detect names run pass two, as no other can
// be lost by the edit.
func detectedFirst(missed []lang.Mutant, detect, passTwo func(missed []lang.Mutant) ([]lang.Mutant, string)) ([]lang.Mutant, string) {
	detected, problem := detect(missed)
	if problem != "" || len(detected) == 0 {
		return nil, problem
	}
	return passTwo(detected)
}
