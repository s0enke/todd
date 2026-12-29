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

// A chosen test the map has no time for (test_new, which the edit adds)
// widens the limit to the whole package's map limit, also below the test
// timeout (#1066, #1367): it is cut short only if it is slower than its
// package's tests together.
func TestSelectionForWidensTheLimitForAnUntimedTest(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	test := ". ./calc.toy\ntest_add() {\n\tadd 1 2\n}\ntest_sub() {\n\tsub 3 1\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod, "calc_test.toy": test})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: ".", Test: "test_sub", Elapsed: 3 * time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
	}}
	for _, row := range []struct {
		name          string
		timeout, want time.Duration
	}{
		{"the package's", time.Second, runner.Limit(4 * time.Second)},
		{"below the timeout", time.Hour, runner.Limit(4 * time.Second)},
	} {
		t.Run(row.name, func(t *testing.T) {
			s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{TestTimeout: row.timeout}, root, map[string]string{"calc_test.toy": test + "test_new() {\n\tadd 1 1\n}\n"}, SelectionFacts{File: "calc_test.toy", Content: test + "test_new() {\n\tadd 1 1\n}\n"})

			if got := s.For(".", []string{"add"}).Limit; got != row.want {
				t.Errorf("limit %s, want %s", got, row.want)
			}
		})
	}
}
