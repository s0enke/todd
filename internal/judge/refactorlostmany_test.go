package judge

import (
	"fmt"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// RefactorTests names the lost mutants in order whatever the map order:
// past one map group the order is by hash, so 64 come out in order by
// chance next to never (eight fit one group, which only rotates: 1 in 8).
func TestRefactorTestsManyLostInOrder(t *testing.T) {
	lost := map[lang.Mutant]bool{}
	var names []string
	for line := 10; line < 74; line++ {
		lost[lang.Mutant{File: "a.go", Line: line, Mutator: "branch/if"}] = true
		names = append(names, fmt.Sprintf("a.go:%d branch/if", line))
	}

	got := RefactorTests(lost, lost)

	if want := "after this test edit the tests no longer detect " + strings.Join(names, ", ") + ": keep the checks that detected these mutants"; got.Reason != want {
		t.Errorf("reason %q, want %q", got.Reason, want)
	}
}
