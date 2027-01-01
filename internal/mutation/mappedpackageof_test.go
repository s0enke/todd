package mutation

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/cached"
)

// mappedPackageOf is mappedPackageIn with the answers in oc.
func mappedPackageOf(l lang.Language, c runner.Config, oc *outcomes.Check, root, pkg string, funcs []string, ids string, mutated, _ map[string]string, keep func(lang.Mutant) bool, r mappedRun) ([]lang.Mutant, string) {
	kept := cached.NewAnswers(cached.Check{Store: func() *outcomes.Check { return oc }, Root: root, Events: c})
	tree := &testrun.View{Without: func(path string) bool { return l.Classify(path) == lang.Test }}
	return mappedPackageIn(l, c, kept, root, pkg, funcs, ids, mutated, tree, keep, r)
}
