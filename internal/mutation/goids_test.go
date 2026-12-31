package mutation

import "github.com/s0enke/todd/internal/lang/golang"

// Go has both kinds of test ids that the detection map asks an adapter for.
// The core asks by a type assertion, so the build does not notice a changed
// signature in the adapter. Without TestIDs no answer is stored; without
// ReachTestIDs the ids are coarser, and fewer answers are taken (#1037).
var (
	_ testIDer  = golang.Go{}
	_ reachIDer = golang.Go{}
)
