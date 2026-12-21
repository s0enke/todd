package mutation

import (
	"github.com/s0enke/todd/internal/runport"
	"github.com/s0enke/todd/internal/runwire"
)

// Kept is the port to the kept maps this package asks.
var Kept runport.KeptMaps = runwire.Kept()
