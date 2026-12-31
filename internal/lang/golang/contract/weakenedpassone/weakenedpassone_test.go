// Package weakenedpassone holds the contract of weakened's pass-one wiring
// on Go (#1148). It is its own package so its first-test-file edit takes
// todd's fast path (#139, Q56), as passone's does.
package weakenedpassone

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/weakened"
)

// A weakened test takes its mutants through pass one (#1148): the coverage
// map's Packages value for a package below the root ("calc") is the dir of
// its mutants' files, so every pass-one run is of calc, the helper names
// every mutant it took, and the weakened TestAdd still loses Add's catch.
func TestWeakenedTakesPassOne(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"add\")\n\t}\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc/calc_test.go": test,
	})
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_PASS_ONE=helper", "TODD_METRICS=" + metrics, "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})
	c.Base = "HEAD"
	weak := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(2, 3)\n}\n"
	after := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{"example.com/calc/calc", "TestAdd"}: true}}

	_, _, lost, problem := weakened.OfLost(runwire.Broker, runwire.Kept, git.Adapter{}, golang.Go{}, c, root, "calc/calc_test.go", weak, after)

	if problem != "" || len(lost) == 0 {
		t.Fatalf("lost %v, problem %q; want Add's mutants lost", lost, problem)
	}
	b, err := os.ReadFile(metrics)
	if err != nil {
		t.Fatal(err)
	}
	var killed float64
	n := 0
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var m map[string]any
		if err := d.Decode(&m); err != nil {
			t.Fatal(err)
		}
		if m["msg"] != "pass 1 caught" {
			continue
		}
		n++
		if m["package"] != "calc" || m["fallback"] != 0.0 || m["problem"] != "" {
			t.Errorf("pass 1 caught %v; want package calc, no fallback, no problem", m)
		}
		killed += m["killed"].(float64)
	}
	if n == 0 || killed == 0 {
		t.Errorf("%d pass 1 caught lines, %v killed; want a run of calc that kills", n, killed)
	}
}
