package mutation

import (
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// TestOldPartsMissByKey through SetBy (#1362): a part stored under #982's
// key (Whole argv + "part k/n") is not reused (#980), so every old part
// misses once, by key.
func TestSetByOldPartsMissByKey(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	log := filepath.Join(t.TempDir(), "log")
	l := partResolving{resolving{fingerprinted: fingerprinted{}}, "printf 'k V\\nk C\\nk A\\nk B\\n' > report", log}
	tool := partsRun{log: log}
	c := runner.Config{MutationTimeout: time.Minute, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	n := runtime.GOMAXPROCS(0)
	for k := range n {
		c.Outcomes.Start(git.Adapter{}, c).PutReport(nil, func(func([]lang.Unit) time.Duration) []string {
			argv, _ := tool.Mutation(".", nil)
			return append(argv, fmt.Sprintf("part %d/%d", k, n))
		}, nil) // an old part that ran none
	}

	survived, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(tool, c, root), c, escaped, root, ".", nil, nil)

	if got := setIDs(survived); problem != "" || !slices.Equal(got, []string{"A", "B", "C", "V"}) {
		t.Errorf("survived %q, problem %q; want A, B, C, V, the old parts not reused", got, problem)
	}
}
