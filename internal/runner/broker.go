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

// Broker is the broker over the file store as a package variable. The core
// gets its broker as a parameter from the Configurator. Only check.checkEdit
// and tests still read the variable, until #1598.
var Broker MapsBroker = WiredBroker{Kept: Kept}

// WiredBroker is the broker with the real chain, which keeps its maps in Kept.
type WiredBroker struct{ Kept testrun.KeptMaps }

// For is the real chain (Maps) over the store of b.
func (b WiredBroker) For(vcs vcs.VCS, l lang.Language, c Config) testrun.Maps {
	return Maps(b.Kept, vcs, l, c)
}
