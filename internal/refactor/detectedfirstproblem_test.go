package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A problem asking the tests before the edit is detectedFirst's, and pass
// two does not run (#1267); none detected runs no pass two either.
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
