package base

import (
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runport"
)

// Kept is the port to the kept maps this package asks.
var Kept runport.KeptMaps = runner.Kept()

// MapsFor builds the port to the coverage maps a run with c asks.
var MapsFor = runner.Maps
