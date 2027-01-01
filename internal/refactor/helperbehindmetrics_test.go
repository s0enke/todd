package refactor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A map behind in a helper file alone, whose tests all have their recorded
// shape, is mapped again by ChangedTestsSince itself, so its metrics line
// has the cost (#1197, roborev 4096).
func TestTheMetricsLineHasTheMapRunForAHelperTheMapIsBehindIn(t *testing.T) {
	root := helperBehind(t)
	c := headConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", sinceCalc))

	b, _ := os.ReadFile(c.Metrics)
	if !strings.Contains(string(b), `"last_green_mapped":true`) {
		t.Errorf("metrics %s; want a line with last_green_mapped true", b)
	}
}
