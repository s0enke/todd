package base

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runport"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs"
)

// Kept is the port to the kept maps this package asks.
var Kept runport.KeptMaps = runwire.Kept()

// MapsBuilder builds the port to the coverage maps a run with c asks.
type MapsBuilder func(vcs vcs.VCS, l lang.Language, c runner.Config) runport.Maps

// MapsFor is the builder this package asks.
var MapsFor MapsBuilder = runwire.Maps
