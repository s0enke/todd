package mutation

import (
	"github.com/s0enke/todd/internal/lang"
)

// limitCapturingPassOne is a preparingPassOne that records the run SetBy hands
// its PassOneFor (#1135).
type limitCapturingPassOne struct {
	preparingPassOne
	got *lang.PassOneRun
}

func (p limitCapturingPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	*p.got = run
	return p.preparingPassOne.PassOneFor(run)
}
