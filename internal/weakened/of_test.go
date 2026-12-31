package weakened

import (
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// Of: for a test edit after which the tests are red (after), the tests
// it changed that passed before and still pass (touched, #352) and the
// confirmed lost mutants they
// caught before that no passing test catches after it (Q71).
func Of(l lang.Language, c runner.Config, root, file, content string, after judge.State) (touched []string, confirmed []lang.Mutant, problem string) {
	touched, _, confirmed, problem = OfLost(runwire.Broker, runwire.Kept, git.Adapter{}, l, c, root, file, content, after)
	return touched, confirmed, problem
}
