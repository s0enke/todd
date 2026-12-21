package base

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runport"
)

// Kept is the port to the kept maps this package asks.
var Kept runport.KeptMaps = runner.Kept()

// MapsBuilder builds the port to the coverage maps a run with c asks.
type MapsBuilder func(vcs vcs.VCS, l lang.Language, c runner.Config) runport.Maps

// MapsFor is the builder this package asks.
var MapsFor MapsBuilder = runner.Maps
