package mutation

import (
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A part stored under #982's key (Whole argv + "part k/n") is not reused
// (#980): that deal counted a phantom checksum, so an old part may hold
// other mutants than the new deal gives it, and a check mixing it with a
// fresh part could miss some. Every old part misses once, by key.
func TestOldPartsMissByKey(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	log := filepath.Join(t.TempDir(), "log")
	l := partResolving{resolving{fingerprinted: fingerprinted{}}, "printf 'k V\\nk C\\nk A\\nk B\\n' > report", log}
	tool := partsRun{log: log}
	c := runner.Config{MutationTimeout: time.Minute, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	n := runtime.GOMAXPROCS(0)
	for k := range n {
		c.Outcomes.Start(c).PutReport(nil, func(func([]lang.Unit) time.Duration) []string {
			argv, _ := tool.Mutation(".", nil)
			return append(argv, fmt.Sprintf("part %d/%d", k, n))
		}, nil) // an old part that ran none
	}

	survived, problem := Set(l, tool, c, escaped, root, ".", nil, nil)

	if got := setIDs(survived); problem != "" || !slices.Equal(got, []string{"A", "B", "C", "V"}) {
		t.Errorf("survived %q, problem %q; want A, B, C, V, the old parts not reused", got, problem)
	}
}
