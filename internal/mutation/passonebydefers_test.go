package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// PassOneBy of a lang.Resolver runs its packages in slots, so its helper
// defers a wall timeout to a rerun alone in place of rerunning it under the
// other packages' load (#1427): t1 escaped its rerun alone.
func TestPassOneByDefersTimeouts(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var runs []lang.PassOneRun
	l := deferringPassOne{preparingPassOne{preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, t.TempDir() + "/argvs"}, t.TempDir() + "/log", "echo 7 > pre"}, nil}, &runs}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	targets := map[string]cycle.Target{".": {Funcs: []string{"A"}}}

	_, problem := PassOneBy(toddignore.VCS, targets, l, plainSelection(l, c, root), c, root, nil, func(lang.Mutant) bool { return true })

	if problem != "" {
		t.Fatal(problem)
	}
	if len(runs) != 2 || runs[0].Reruns != "defer" || runs[1].Reruns != "alone" {
		t.Errorf("helper runs = %+v; want one that defers its timeouts, then t1's rerun alone", runs)
	}
}
