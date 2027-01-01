package testrun

import "github.com/s0enke/todd/internal/lang"

// PassesQ asks which packages are known to pass on a tree from the stored
// passes of their tests (#415).
type PassesQ struct {
	Root  string            // the project's root
	Files map[string]string // files set over the root's
	Units []lang.Unit       // only its whole packages can have an answer
	Tests []lang.Unit       // the mapped tests, of any package
}

// PassesA is the answer to PassesQ. A stored pass means that the package built
// on that tree and that this test passed there. It says nothing of the other
// tests, so the package's own unit gets no result.
type PassesA struct {
	Passed map[lang.UnitID]bool // the stored passes of the packages answered, never nil
	Rest   []lang.Unit          // left to run
}

// Passes answers for packages from stored passes. Nothing runs.
type Passes interface {
	Passes(q PassesQ) PassesA
}
