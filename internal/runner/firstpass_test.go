package runner

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A run of units with FirstPass set runs those whole-package units after
// its units until one passes, if the language can (#418). FirstFailure wins
// over it (Q80); a language without it runs them with the units.
func TestUnitsCommandFirstPass(t *testing.T) {
	units := []lang.Unit{{Package: "p", Test: "TestP"}}
	first := []lang.Unit{{Package: "q"}, {Package: "r"}}
	all := slices.Concat(units, first)
	minute := func([]lang.Unit) time.Duration { return time.Minute }
	for _, c := range []struct {
		name string
		l    lang.Language
		c    Config
		want []string
	}{
		{"first pass", firstPasser{}, Config{FirstPass: first}, firstPasser{}.FirstPassCommand(minute, units, first)},
		{"none asked", firstPasser{}, Config{}, firstPasser{}.UnitsCommand(minute, units)},
		{"first failure wins", firstPassFailFast{}, Config{FirstPass: first, FirstFailure: true}, firstPassFailFast{}.FirstFailureCommand(minute, all)},
		{"language without it", plain{firstPasser{}}, Config{FirstPass: first}, firstPasser{}.UnitsCommand(minute, all)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := UnitsCommand(c.l, c.c, minute, units); !slices.Equal(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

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
