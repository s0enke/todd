package mutation

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// The "pass 1 stats" line carries the helper's vet findings by analyzer
// (#1276), so the metrics show which analyzers drive the vet fallbacks.
func TestSetPassOneLogsVetFindings(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := statsReporting{preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}, lang.PassOneStats{VetFindings: map[string]int{"composites": 3}}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")

	if _, problem := Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	lines := metricsNamed(t, c.Metrics, "pass 1 stats")
	if want := map[string]any{"composites": float64(3)}; len(lines) != 1 || !reflect.DeepEqual(lines[0]["vetFindings"], want) {
		t.Errorf("pass 1 stats lines = %v; want one with vetFindings %v", lines, want)
	}
}
