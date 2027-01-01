package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// A problem asking was or running pass two denies as todd-error, with the
// problem as the reason (#1267).
func TestLostOfProblem(t *testing.T) {
	m := lang.Mutant{File: "calc.toy", Line: 1, Mutator: "m"}
	held := func([]lang.Mutant) (map[lang.Mutant]bool, string) { return map[lang.Mutant]bool{m: true}, "" }
	caught := func([]lang.Mutant) ([]lang.Mutant, string) { return nil, "" }
	for _, c := range []struct {
		name    string
		was     func([]lang.Mutant) (map[lang.Mutant]bool, string)
		passTwo func([]lang.Mutant) ([]lang.Mutant, string)
		want    string
	}{
		{"was", func([]lang.Mutant) (map[lang.Mutant]bool, string) { return nil, "no last green" }, caught, "no last green"},
		{"pass two", held, func([]lang.Mutant) ([]lang.Mutant, string) { return nil, "no run" }, "no run"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if v := judge.OfLost(lostAnswer([]lang.Mutant{m}, c.was, c.passTwo, func(l []lang.Mutant) ([]lang.Mutant, string) { return l, "" })); v.Cause != "todd-error" || v.Reason != c.want {
				t.Errorf("verdict %+v; want todd-error %q", v, c.want)
			}
		})
	}
}
