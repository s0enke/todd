package todd_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Two cuts in a row of a test-only package, on the same production code
// (#658, Q94): no test detects Add's mutants, so the first cut's pass 2
// runs both covering tests on them and records that (its run on the tree
// before the cut then runs only the old TestE2E). The second cut's pass 2
// runs only the cut test, whose id changed, and gives the same verdict.
// The "pass 2 mutant" metrics lines count each mutant's units.
func TestSecondCutRunsOnlyTheCutTestInPassTwo(t *testing.T) {
	t.Parallel()
	e2e := func(note string) string {
		return "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc TestE2E(t *testing.T) {\n\tt.Log(\"" + note + "\", calc.Add(2, 3))\n}\n"
	}
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	dir := fixture(t, map[string]string{
		"calc.go":         prodAdd,
		"calc_test.go":    "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(2, 3)\n}\n",
		"e2e/add_test.go": e2e("sum"),
	})
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_METRICS=" + metrics, "TODD_CACHE=" + t.TempDir()}
	check := func(content string) (verdict string, units []int) {
		t.Helper()
		from := len(passTwoUnits(t, metrics))
		stdout, _ := todd(t, dir, content, env, "check", dir, "e2e/add_test.go")
		var got struct{ Verdict, Cause, Reason string }
		if err := json.Unmarshal([]byte(stdout), &got); err != nil {
			t.Fatalf("stdout %q (%v)", stdout, err)
		}
		return got.Verdict + " " + got.Cause, passTwoUnits(t, metrics)[from:]
	}
	first, before := check(e2e("the sum"))
	write(t, filepath.Join(dir, "e2e/add_test.go"), e2e("the sum"))

	second, after := check(e2e("Add's sum"))

	if first != "allow refactor" || second != first || len(before) == 0 || len(after) == 0 {
		t.Fatalf("first cut %s, pass 2 units %v; second %s, %v; want the same allow refactor, both with pass 2 runs", first, before, second, after)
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
