package base

import (
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
)

// Kept is the port to the kept maps this package asks.
var Kept testrun.KeptMaps = runwire.Kept()

// MapsBuilder is the broker of the coverage maps port (Cockburn's repository
// broker, dependency lookup): the configuration root sets it, the core asks
// it which maps a run asks.
type MapsBuilder interface {
	// For is the coverage maps port a run of l with c asks.
	For(l lang.Language, c runner.Config) testrun.Maps
}

// MapsFor is the broker this package asks.
var MapsFor MapsBuilder = runwire.Broker{VCS: git.Adapter{}}
