package mutation

import "github.com/s0enke/todd/internal/lang"

// answers is where the detection map keeps the answers of a package's
// functions under one key (#1391, #2068).
type answers struct {
	fresh func(*lang.Reads) string
}

// unfit is the first mutant of ds that an answer under a's key can't have, and
// why; "" if there is none.
func (a answers) unfit([]detection) (mutant, why string) { return "", "" }
