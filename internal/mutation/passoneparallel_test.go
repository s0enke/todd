package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// rendezvous is a mutation run of package a or b that marks itself in dir,
// waits for the other's mark and then writes an empty report: it ends only
// if both runs overlap.
type rendezvous struct {
	toy.Toy
	dir string
}

func (r rendezvous) Mutation(pkg string, _ []string) ([]string, string) {
	other := map[string]string{"a": "b", "b": "a"}[pkg]
	return []string{"sh", "-c", `: > "$1/$2"; until [ -e "$1/$3" ]; do sleep 0.05; done; : > report`, "sh", r.dir, pkg, other}, "report"
}

// Pass one runs its packages' mutation runs at once, up to GOMAXPROCS
// (#933): two runs that each wait for the other both end. Needs GOMAXPROCS
// of 2 or more.
func TestPassOneMappedRunsPackagesAtOnce(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	c := runner.Config{MutationTimeout: 5 * time.Second}
	targets := map[string]cycle.Target{"a": {Whole: true}, "b": {Whole: true}}

	_, problem := PassOneMapped(targets, toy.Toy{}, rendezvous{dir: t.TempDir()}, c, root, nil, func(lang.Mutant) bool { return true })

	if problem != "" {
		t.Errorf("problem %q, want both runs to end", problem)
	}
}
