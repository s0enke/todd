package mutation

import (
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lost"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// ConfirmLost confirms the lost mutants one at a time (lost.FirstConfirmed),
// timing each unit set once, and logs one "lost confirm" line with the
// candidate, tried and confirmed counts and the elapsed ms (#549).
func ConfirmLost(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, candidates []lang.Mutant, units func(lang.Mutant) []lang.Unit) ([]lang.Mutant, string) {
	caught := Confirming(vcs, l, c, root, files)
	tried := 0
	start := time.Now()
	confirmed, problem := lost.FirstConfirmed(candidates, units, func(ms []lang.Mutant, u func(lang.Mutant) []lang.Unit) ([]bool, string) {
		tried++
		return caught(ms, u)
	})
	c.Emit(domainevent.LostConfirmed{Candidates: len(candidates), Tried: tried, Confirmed: len(confirmed), Took: time.Since(start)})
	return confirmed, problem
}
