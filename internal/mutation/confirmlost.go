package mutation

import (
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lost"
	"github.com/s0enke/todd/internal/runner"
)

// ConfirmLost confirms the lost mutants one at a time (lost.FirstConfirmed),
// timing each unit set once, and logs one "lost confirm" line with the
// candidate, tried and confirmed counts and the elapsed ms (#549).
func ConfirmLost(l lang.Language, c runner.Config, root string, files map[string]string, candidates []lang.Mutant, units func(lang.Mutant) []lang.Unit) ([]lang.Mutant, string) {
	caught := Confirming(l, c, root, files)
	tried := 0
	start := time.Now()
	confirmed, problem := lost.FirstConfirmed(candidates, units, func(ms []lang.Mutant, u func(lang.Mutant) []lang.Unit) ([]bool, string) {
		tried++
		return caught(ms, u)
	})
	c.LogLine("lost confirm", "candidates", len(candidates), "tried", tried, "confirmed", len(confirmed), "ms", time.Since(start).Milliseconds())
	return confirmed, problem
}
