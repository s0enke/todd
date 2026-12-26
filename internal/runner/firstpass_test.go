package runner

import (
	"slices"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// firstPasser is toy with a run of units that stops at the first passing
// package (lang.FirstPass): here toy's run of each, marked and apart.
type firstPasser struct{ toy.Toy }

func (k firstPasser) FirstPassCommand(limit func([]lang.Unit) time.Duration, units, first []lang.Unit) []string {
	return slices.Concat([]string{"first-pass"}, k.UnitsCommand(limit, units), []string{"--"}, k.UnitsCommand(limit, first))
}

// firstPassFailFast is firstPasser that can also stop at the first failure.
type firstPassFailFast struct{ firstPasser }

func (k firstPassFailFast) FirstFailureCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return append([]string{"first-failure"}, k.UnitsCommand(limit, units)...)
}
