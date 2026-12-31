package runwire

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// Broker is the broker over the file store as a package variable. The core
// gets its broker as a parameter from the Configurator. Only check.checkEdit
// and tests still read the variable, until #1598.
var Broker runner.MapsBroker = WiredBroker{Kept: Kept}

// WiredBroker is the broker with the real chain, which keeps its maps in Kept.
type WiredBroker struct{ Kept testrun.KeptMaps }

// For is the real chain (Maps) over the store of b.
func (b WiredBroker) For(vcs vcs.VCS, l lang.Language, c runner.Config) testrun.Maps {
	return Maps(b.Kept, vcs, l, c)
}
