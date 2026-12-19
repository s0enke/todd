package refactor

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// timedOutRun is a plain run that ends at once as a timeout would.
func timedOutRun(lang.Language, runner.Config, string, map[string]string, []lang.Unit) (lang.Result, string, map[lang.UnitID]bool, string) {
	return lang.Amber, "timeout", nil, ""
}

// A plain rerun that times out says nothing of its units: it is the
// caller's problem (todd-error), so no failing unit confirms a kill.
func TestPassingAtTimeout(t *testing.T) {
	m := lang.Mutant{ID: "m"}
	units := map[lang.Mutant][]lang.Unit{m: {{Package: ".", Test: "test_slow", Failed: true}}}

	if _, _, problem := passingAtBy(timedOutRun, toy.Toy{}, headConfig(), t.TempDir(), []lang.Mutant{m}, []lang.Mutant{m}, units); !strings.Contains(problem, "the run ended timeout") {
		t.Errorf("problem %q; want the timed-out rerun named", problem)
	}
}
