package mutation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A whole-package choice is logged as a "selection" line with the package
// and why (#1330): no fallback to every test is silent. A chosen set of
// tests logs nothing.
func TestSelectionForLogsAWholePackageChoice(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
	}}
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{Exec: runner.Exec{Metrics: metrics}}, root, nil, SelectionFacts{})

	s.For(".", []string{"sub"})
	s.For(".", []string{"add"})

	b, _ := os.ReadFile(metrics)
	var got []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var rec map[string]any
		if json.Unmarshal([]byte(l), &rec) == nil && rec["msg"] == "selection" {
			got = append(got, rec)
		}
	}
	if len(got) != 1 || got[0]["package"] != "." || got[0]["whole"] != "no unit ran funcs" {
		t.Errorf("selection lines %v, want one: package \".\", whole \"no unit ran funcs\"", got)
	}
}
