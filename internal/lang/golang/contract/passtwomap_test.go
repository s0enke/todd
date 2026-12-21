package contract

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// Two cuts in a row of a test-only package, on the same production code
// (#658, Q94): the committed TestE2E checks Add, each cut only logs, and
// the checking version is written back between the cuts. No test detects
// Add's mutants after a cut, so the first cut's pass 2 runs both covering
// tests on them and records that. The second cut's pass 2 runs only the
// cut test, whose id changed, and gives the same verdict. The "pass 2
// mutant" metrics lines count each mutant's units. GOFLAGS is cleared, as
// for the contract rows (#166).
func TestSecondCutRunsOnlyTheCutTestInPassTwo(t *testing.T) {
	t.Parallel()
	e2e := func(note string) string {
		return "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc TestE2E(t *testing.T) {\n\tt.Log(\"" + note + "\", calc.Add(2, 3))\n}\n"
	}
	checking := "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc TestE2E(t *testing.T) {\n\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"sum\")\n\t}\n}\n"
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	dir := fixture.Committed(t, map[string]string{
		"go.mod":          "module example.com/calc\n\ngo 1.24\n",
		"calc.go":         "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go":    "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(2, 3)\n}\n",
		"e2e/add_test.go": checking,
	})
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_METRICS=" + metrics, "TODD_CACHE=" + t.TempDir(), "GOFLAGS="}
	check := func(content string) (verdict string, units []int) {
		t.Helper()
		from := len(passTwoUnits(t, metrics))
		got := check.Check(base.MapsFor, base.Kept, git.Adapter{}, golang.Go{}, runner.ConfigFrom(env), dir, "e2e/add_test.go", content)
		return got.Verdict + " " + got.Cause, passTwoUnits(t, metrics)[from:]
	}
	first, before := check(e2e("the sum"))
	fixture.WriteFile(t, filepath.Join(dir, "e2e/add_test.go"), checking)

	second, after := check(e2e("Add's sum"))

	if first != "deny test-weakened" || second != first || len(before) == 0 || len(after) == 0 {
		t.Fatalf("first cut %s, pass 2 units %v; second %s, %v; want the same deny test-weakened, both with pass 2 runs", first, before, second, after)
	}
	if !slices.Contains(before, 2) {
		t.Errorf("first cut's pass 2 units %v, want a run of 2: TestAdd and TestE2E", before)
	}
	for _, n := range after {
		if n != 1 {
			t.Errorf("second cut's pass 2 units %v, want 1 each: only the cut TestE2E", after)
		}
	}
}

// passTwoUnits are the units of each "pass 2 mutant" line in the metrics
// file at path, in order; none if it is missing.
func passTwoUnits(t *testing.T, path string) []int {
	t.Helper()
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var units []int
	for d := json.NewDecoder(f); d.More(); {
		var rec struct {
			Msg   string
			Units int
		}
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg == "pass 2 mutant" {
			units = append(units, rec.Units)
		}
	}
	return units
}
