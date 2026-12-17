package golang

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// PassOneStats names the mutants a deferring helper listed as timed out
// (#1427), so todd reruns them alone after every package.
func TestPassOneStatsTimedOut(t *testing.T) {
	got := (Go{}).PassOneStats([]byte(`{"killed":[],"timedOut":[{"mutator":{"mutatorName":"m","originalFilePath":"calc/a.go","originalStartLine":3},"diff":"d","id":"x1"}]}`))
	want := []lang.Mutant{{File: "calc/a.go", Line: 3, Mutator: "m", Diff: "d", ID: "x1"}}
	if len(got.TimedOut) != 1 || got.TimedOut[0] != want[0] {
		t.Errorf("PassOneStats.TimedOut = %+v; want %+v", got.TimedOut, want)
	}
}
