package mutation

import (
	"bytes"

	"github.com/s0enke/todd/internal/lang"
)

// Back moves m, a mutant of now, back to old, the file at the last green
// (kept: each line of old kept with its line in now, as lang.Keeper says).
// A file unchanged since needs no move (#1199): m stays as it is, even with
// comment lines in its diff that MovedBack can't place.
func Back(m lang.Mutant, old, now []byte, kept map[int]int) (lang.Mutant, bool) {
	if bytes.Equal(old, now) {
		return m, true
	}
	return MovedBack(m, string(old), kept)
}
