package mutation

import (
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs"
)

// formPassOneBy is PassOneBy as a passOneForm.
func formPassOneBy(vcs vcs.VCS, targets map[string]cycle.Target, l lang.Language, s Selection, c runner.Config, root string, mutated map[string]string, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	return PassOneBy(runwire.Broker, vcs, targets, l, s, c, root, mutated, keep)
}

// formPassOneMappedBy is PassOneMappedBy as a passOneForm.
func formPassOneMappedBy(vcs vcs.VCS, targets map[string]cycle.Target, l lang.Language, s Selection, c runner.Config, root string, mutated map[string]string, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	return PassOneMappedBy(runwire.Broker, vcs, targets, l, s, c, root, mutated, keep)
}
