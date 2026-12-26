package runner

import (
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// askedFirstPass is askedUnits with a run that stops at the first passing
// package (lang.FirstPass): it asks for first_<package> after its units.
type askedFirstPass struct{ askedUnits }

func (k askedFirstPass) FirstPassCommand(limit func([]lang.Unit) time.Duration, units, first []lang.Unit) []string {
	argv := k.UnitsCommand(limit, units)
	for _, u := range first {
		argv = append(argv, "first_"+u.Package)
	}
	return argv
}
