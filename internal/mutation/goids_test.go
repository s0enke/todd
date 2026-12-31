package mutation

import "github.com/s0enke/todd/internal/lang/golang"

// Go has both kinds of test ids that the detection map asks an adapter for.
// The core asks by a type assertion: without this pin, a changed signature
// in the adapter turns the stored answers off, and no test fails (#1037).
var (
	_ testIDer  = golang.Go{}
	_ reachIDer = golang.Go{}
)
