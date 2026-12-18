package refactor

import (
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A plain rerun that times out says nothing of its units: it is the
// caller's problem (todd-error), so no failing unit confirms a kill.
func TestPassingAtTimeout(t *testing.T) {
	tree := passingAtTree(t, "test_slow() {\n\tsleep 60\n}\n")
	c := headConfig()
	c.Until = time.Now().Add(5 * time.Second) // the run starts, and is killed at the deadline
	m := lang.Mutant{ID: "m"}
	units := map[lang.Mutant][]lang.Unit{m: {{Package: ".", Test: "test_slow", Failed: true}}}

	if _, _, problem := passingAt(toy.Toy{}, c, tree, []lang.Mutant{m}, []lang.Mutant{m}, units); !strings.Contains(problem, "the run ended timeout") {
		t.Errorf("problem %q; want the timed-out rerun named", problem)
	}
}
