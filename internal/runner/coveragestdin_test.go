package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// unitsStdin is toy whose units command prints what it gets on stdin.
type unitsStdin struct{ toy.Toy }

func (unitsStdin) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Stdin: []byte("package piped\n"), Argv: []string{"cat"}}
}

// The units command gets its Stdin on stdin (#1808).
func TestCoverageUnitsPassesStdin(t *testing.T) {
	t.Parallel()

	_, _, err, got, perr := CoverageUnits(unitsStdin{}, ConfigFrom(nil), nil, t.TempDir())

	if err != nil || perr != nil || got.Packages["piped"] != "piped" {
		t.Errorf("packages %v (%v, %v), want piped", got.Packages, err, perr)
	}
}
