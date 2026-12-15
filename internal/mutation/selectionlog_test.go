package mutation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A selection whose coverage map fails to load logs the problem as a
// "selection" line of the package (#1326): the run then falls back to
// every test of the package, and the metrics show why.
func TestTestsRunningLogsAFailedMapLoad(t *testing.T) {
	t.Parallel()
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	c := runner.Config{Exec: runner.Exec{Metrics: metrics}}

	TestsRunning(toy.Toy{}, c, filepath.Join(t.TempDir(), "missing"), ".", "a.go", "", nil)

	b, _ := os.ReadFile(metrics)
	var got []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var rec map[string]any
		if json.Unmarshal([]byte(l), &rec) == nil && rec["msg"] == "selection" {
			got = append(got, rec)
		}
	}
	if len(got) != 1 || got[0]["package"] != "." || !strings.Contains(got[0]["problem"].(string), "could not copy the project") {
		t.Errorf("selection lines %v, want one with the map's problem", got)
	}
}
