package judge

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A deny for 12 survivors names 10 of them (#2020). The numbers are literal:
// a test that names MaxListed follows a change of it.
func TestOverImplementedNamesTen(t *testing.T) {
	var left []lang.Mutant
	for i := range 12 {
		left = append(left, lang.Mutant{File: "c.go", Line: i + 1, Mutator: "branch/if"})
	}

	reason := OverImplemented(left).Reason

	if named := strings.Count(reason, "c.go:"); named != 10 || !strings.Contains(reason, " and 2 more:") {
		t.Errorf("reason %q names %d survivors, want 10 and 2 more", reason, named)
	}
}
