package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
)

// PassOneBy's packages, the check's own pass one, run as the mapped ones
// do: two at once for a Resolver (#1427).
func TestPassOneRunsTwoPackagesAtOnce(t *testing.T) {
	f := &inFlight{}
	targets := map[string]cycle.Target{"a": {Whole: true}, "b": {Whole: true}, "c": {Whole: true}}

	left, problem := passOneOf(targets, parallelResolver{}, func(lang.Mutant) bool { return true }, func(pkg string, _ []string) (map[lang.Mutant]bool, string) {
		f.run()
		return map[lang.Mutant]bool{{File: pkg}: true}, ""
	})

	if problem != "" {
		t.Fatal(problem)
	}
	if f.max != 2 {
		t.Errorf("%d package runs at once, want 2 (passOnePackages)", f.max)
	}
	if len(left) != 3 {
		t.Errorf("left %v, want a, b and c's mutants", left)
	}
}
