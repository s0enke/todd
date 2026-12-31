package runner

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// MapsBroker is what the core asks for the coverage maps port of a run of l
// with c (#1728). The VCS port is a part of the question: a check can wrap it.
type MapsBroker interface {
	For(vcs vcs.VCS, l lang.Language, c Config) testrun.Maps
}
