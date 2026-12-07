package mutation

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// The helper sub-path stores its report only once the report reads (Q74, #350):
// a report that does not parse is not stored, so the next check runs the helper
// again instead of hitting a stored report it can never read. The helper logs
// an "x" per run to runs; parse always fails here.
func TestSetPassOneStoresOnlyReadReports(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	runs := filepath.Join(dir, "runs")
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "echo x >> " + runs + "; printf 'e e1\\nk k1\\n' > report"}}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	unparsable := func([]byte) ([]lang.Mutant, error) { return nil, errors.New("unparsable report") }

	for pass := 0; pass < 2; pass++ {
		Set(l, l, c, unparsable, root, ".", nil, []string{"A"})
	}

	if b, err := os.ReadFile(runs); err != nil || strings.Count(string(b), "x") != 2 {
		t.Errorf("helper runs %q (err %v); want two — an unparsed report is not stored, so the re-check runs the helper again", b, err)
	}
}
