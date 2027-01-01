package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A listing's planned run names its path listing, so the metrics tell it
// from a wrapper run of the mutants.
func TestListLogsPathListing(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	c := runner.LoadConfig()
	var heard domaineventtest.Memory
	c.Events = &heard

	if _, problem := List(git.Adapter{}, toy.Toy{}, c, root, nil, ".", []string{"add"}); problem != "" {
		t.Fatal(problem)
	}
	if runs := plannedRuns(t, &heard); len(runs) != 1 || runs[0].Path != "listing" {
		t.Errorf("planned runs %+v; want one with path listing", runs)
	}
}
