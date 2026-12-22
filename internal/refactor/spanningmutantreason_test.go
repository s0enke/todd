package refactor

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The todd-error for a kept-line mutant spanning a changed line names the
// mutant and a way out (Q135, #1643): it survived pass two, so a test that
// detects it, in a step of its own, lets the same edit through.
func TestSpanningMutantReasonNamesWayOut(t *testing.T) {
	got := spanningMutantReason(lang.Mutant{File: "internal/base/head.go", Line: 78, Mutator: "branch/if"})

	for _, want := range []string{
		"internal/base/head.go:78 branch/if",
		"(#1194)",
		"no test detects it",
		"add a test that detects it in a step of its own, then make the same edit again",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("got %q, want it to contain %q", got, want)
		}
	}
}
