package runner

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// UnitsCommand with first-pass units runs those whole-package units after
// its units until one passes, if the language can (#418). FirstFailure wins
// over it (Q80); a language without it runs them with the units.
func TestUnitsCommandTakesFirstPassUnits(t *testing.T) {
	units := []lang.Unit{{Package: "p", Test: "TestP"}}
	first := []lang.Unit{{Package: "q"}, {Package: "r"}}
	all := slices.Concat(units, first)
	minute := func([]lang.Unit) time.Duration { return time.Minute }
	for _, tc := range []struct {
		name  string
		l     lang.Language
		c     Config
		first []lang.Unit
		want  []string
	}{
		{"first pass", passesFirst{}, Config{}, first, passesFirst{}.FirstPassCommand(minute, units, first)},
		{"none asked", passesFirst{}, Config{}, nil, passesFirst{}.UnitsCommand(minute, units)},
		{"first failure wins", passesFirstFailsFast{}, Config{FirstFailure: true}, first, passesFirstFailsFast{}.FirstFailureCommand(minute, all)},
		{"language without it", plain{passesFirst{}}, Config{}, first, passesFirst{}.UnitsCommand(minute, all)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := UnitsCommand(tc.l, tc.c, minute, units, tc.first...); !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// passesFirst is toy with a run of units that stops at the first passing
// package (lang.FirstPass): here toy's run of each, marked and apart.
type passesFirst struct{ toy.Toy }

func (k passesFirst) FirstPassCommand(limit func([]lang.Unit) time.Duration, units, first []lang.Unit) []string {
	return slices.Concat([]string{"first-pass"}, k.UnitsCommand(limit, units), []string{"--"}, k.UnitsCommand(limit, first))
}

// passesFirstFailsFast is passesFirst that can also stop at the first
// failure.
type passesFirstFailsFast struct{ passesFirst }

func (k passesFirstFailsFast) FirstFailureCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return append([]string{"first-failure"}, k.UnitsCommand(limit, units)...)
}
