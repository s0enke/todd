package mutation

import "github.com/s0enke/todd/internal/lang"

// MovedBack moves m, a mutant of a file that is old with lines deleted
// (kept: each line of old kept with its line in that file, as lang.Keeper
// says), back to old (#1028).
func MovedBack(m lang.Mutant, old string, kept map[int]int) (lang.Mutant, bool) {
	return lang.Mutant{}, false
}
