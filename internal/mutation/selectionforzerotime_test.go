package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A chosen test the map knows but has no time for limits the mutant as an
// untimed one does, by the test timeout here (#1330): a limit of 0 would
// leave the mutant to no limit of the selection's own.
func TestSelectionForLimitsATestWithNoTimeByTheTimeout(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{TestTimeout: time.Hour}, root, nil, SelectionFacts{})

	if got := s.For(".", []string{"add"}).Limit; got != time.Hour {
		t.Errorf("limit %s, want the timeout's 1h", got)
	}
}
