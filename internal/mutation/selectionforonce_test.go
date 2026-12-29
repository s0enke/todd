package mutation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A selection chooses for a package's functions once (#1362): SetBy asks
// For for each run and for the pass-one helper, and a whole-package choice
// is logged once.
func TestSelectionForChoosesOnce(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	s := BoundSelection(testruntest.MapOf(lang.CoverageMap{}), toy.Toy{}, runner.Config{Exec: runner.Exec{Metrics: metrics}}, root, nil, SelectionFacts{})

	s.For(".", []string{"add"})
	s.For(".", []string{"add"})

	b, _ := os.ReadFile(metrics)
	n := 0
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var rec map[string]any
		if json.Unmarshal([]byte(l), &rec) == nil && rec["msg"] == "selection" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d selection lines, want one", n)
	}
}
