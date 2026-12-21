package refactor

import (
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
)

// Kept is the port to the kept maps this package asks.
var Kept testrun.KeptMaps = runwire.Kept()
