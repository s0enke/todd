package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A whole-package choice of the passing units is limited by the longer of
// their map limit and the test timeout (#1330): never shorter than the run
// of only them (#1287) or of the whole package.
func TestSelectionForLimitsAWholePackageOfPassingUnits(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	cov := lang.CoverageMap{Packages: map[string]string{".": ".", "other": "other"}, Units: []lang.Unit{
		{Package: ".", Test: "test_broken", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: ".", Test: "test_ok", Elapsed: 2 * time.Second},
		{Package: "other", Test: "test_other", Elapsed: 10 * time.Second}, // never in the run of "."
	}}
	for _, row := range []struct {
		name          string
		timeout, want time.Duration
	}{
		{"the units'", time.Second, runner.Limit(2 * time.Second)},
		{"the timeout", time.Hour, time.Hour},
	} {
		t.Run(row.name, func(t *testing.T) {
			s := NewSelection(toy.Toy{}, runner.Config{TestTimeout: row.timeout}, root, SelectionFacts{Map: cov, Passing: []lang.UnitID{{".", "test_ok"}, {"other", "test_other"}}})

			if got := s.For(".", []string{"add"}).Limit; got != row.want {
				t.Errorf("limit %s, want %s", got, row.want)
			}
		})
	}
}
