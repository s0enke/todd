package refactor

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Before the edit the tests are asked first (Q125, #1273): only the
// survivors they detected run pass two, and those pass two misses too are
// the lost ones' candidates.
func TestDetectedFirst(t *testing.T) {
	held := lang.Mutant{File: "calc.toy", Line: 1, Mutator: "m"}
	killed := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "m"}
	other := lang.Mutant{File: "calc.toy", Line: 3, Mutator: "m"}
	detect := func([]lang.Mutant) ([]lang.Mutant, string) { return []lang.Mutant{held, killed}, "" }
	var ran []lang.Mutant
	passTwo := func(missed []lang.Mutant) ([]lang.Mutant, string) {
		ran = missed
		return []lang.Mutant{held}, ""
	}

	got, problem := detectedFirst([]lang.Mutant{held, killed, other}, detect, passTwo)

	if problem != "" || !slices.Equal(got, []lang.Mutant{held}) || !slices.Equal(ran, []lang.Mutant{held, killed}) {
		t.Errorf("got %v, problem %q, pass two ran %v; want %v from pass two on %v", got, problem, ran, held, []lang.Mutant{held, killed})
	}
}

// A problem asking the tests before the edit is detectedFirst's, and pass
// two does not run (#1273); none detected runs no pass two either.
func TestDetectedFirstSkipsPassTwo(t *testing.T) {
	m := lang.Mutant{File: "calc.toy", Line: 1, Mutator: "m"}
	for _, c := range []struct {
		name    string
		detect  func([]lang.Mutant) ([]lang.Mutant, string)
		problem string
	}{
		{"problem", func([]lang.Mutant) ([]lang.Mutant, string) { return []lang.Mutant{m}, "no run before" }, "no run before"},
		{"none detected", func([]lang.Mutant) ([]lang.Mutant, string) { return nil, "" }, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			passTwo := func(missed []lang.Mutant) ([]lang.Mutant, string) {
				t.Errorf("pass two ran on %v", missed)
				return missed, ""
			}
			if got, problem := detectedFirst([]lang.Mutant{m}, c.detect, passTwo); len(got) > 0 || problem != c.problem {
				t.Errorf("got %v, problem %q; want none, problem %q", got, problem, c.problem)
			}
		})
	}
}
