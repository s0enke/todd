package mutation

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// A listing's pass 1 run line names its path listing, so the metrics tell it
// from a wrapper run of the mutants.
func TestListLogsPathListing(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	c := runner.LoadConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	if _, problem := List(toddignore.VCS, toy.Toy{}, c, root, nil, ".", []string{"add"}); problem != "" {
		t.Fatal(problem)
	}
	lines := preambleRunLines(t, c.Metrics)
	if len(lines) != 1 || lines[0]["path"] != "listing" {
		t.Errorf("pass 1 run lines %v; want one with path listing", lines)
	}
}
