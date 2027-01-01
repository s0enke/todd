package runner

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/testrun"
)

// The port for the package pass asks the store of the check: a package with no
// stored pass leaves a miss in the metrics of the check (#1595).
func TestPassesAsksTheStoreOfTheCheck(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	c := LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: toytest.AskedUnits{}, Root: root}
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	Passes(git.Adapter{}, c).Passes(testrun.PassesQ{Root: root, Units: []lang.Unit{{Package: "p"}}})

	misses := 0
	for _, rec := range toytest.Records(t, c.Metrics) {
		if rec["msg"] == "store miss" && rec["store"] == "package pass" {
			misses++
		}
	}
	if misses != 1 {
		t.Errorf("%d misses of the package pass in the metrics, want 1", misses)
	}
}
