package mutation

import "github.com/s0enke/todd/internal/lang/toy"

// crossTesting is toy whose mutation run of any package runs every
// package's tests (lang.CrossTester).
type crossTesting struct{ toy.Toy }

func (crossTesting) MutationRuns(string, string) bool { return true }
