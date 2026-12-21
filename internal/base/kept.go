package base

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// Kept is the port to the kept maps this package asks.
var Kept testrun.KeptMaps = runwire.Kept()

// MapsBuilder builds the port to the coverage maps a run with c asks.
type MapsBuilder func(vcs vcs.VCS, l lang.Language, c runner.Config) testrun.Maps

// MapsFor is the builder this package asks.
var MapsFor MapsBuilder = runwire.Maps

// With is the broker of b's maps for vcs: an expand step, until the broker
// holds its VCS itself.
func (b MapsBuilder) With(v vcs.VCS) boundMaps { return boundMaps{b, v} }

type boundMaps struct {
	b MapsBuilder
	v vcs.VCS
}

// For is the coverage maps port a run of l with c asks.
func (m boundMaps) For(l lang.Language, c runner.Config) testrun.Maps { return m.b(m.v, l, c) }
